// Copyright 2026 Boyuan-IT-Club
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package router

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/apikey"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/config"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/util/token"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const issuer = "meowpick-api"
const lifetime = 30 * time.Minute

type apiClaims struct {
	jwt.RegisteredClaims
	UserID string             `json:"userId"`
	KeyID  primitive.ObjectID `json:"keyId"`
	Scopes []string           `json:"scopes"`
}

type resolveKey func(context.Context, primitive.ObjectID, string) (apikey.Key, error)
type keyAuth struct {
	secret  []byte
	resolve resolveKey
	slots   chan struct{}
}

func installKeys(r *gin.Engine) {
	var auth *keyAuth
	secret := os.Getenv("MEOWPICK_API_JWT_SECRET")
	cfg := config.GetConfig()
	if secret != "" && cfg != nil {
		if len(secret) < 32 || secret == cfg.Auth.SecretKey {
			panic("API signing secret must be independent and at least 32 bytes")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		store, err := apikey.Open(ctx, cfg.Mongo.URL, cfg.Mongo.DB)
		if err != nil {
			panic("cannot initialize API key store")
		}
		auth = &keyAuth{[]byte(secret), store.Resolve, make(chan struct{}, 30)}
	}
	if auth != nil {
		r.Use(auth.guard)
	}
	r.POST("/api/auth/token", auth.exchange)
}

func scopeFor(method, path string) string {
	switch method + " " + path {
	case "GET /api/proposal/list", "GET /api/proposal/pending", "GET /api/proposal/suggest", "GET /api/proposal/:proposalId", "GET /api/proposal/field-suggestions", "GET /api/changelog/proposal/grouped", "GET /api/changelog/proposal/timeline":
		return apikey.Read
	case "POST /api/proposal/:proposalId/update", "POST /api/proposal/:proposalId/approve", "POST /api/proposal/:proposalId/reject", "POST /api/proposal/:proposalId/revoke":
		return apikey.Review
	case "POST /api/proposal/:proposalId/delete":
		return apikey.Delete
	}
	return ""
}

func deny(c *gin.Context, status int) {
	c.AbortWithStatusJSON(status, gin.H{"code": status, "msg": http.StatusText(status)})
}

func (a *keyAuth) lookup(c *gin.Context, id primitive.ObjectID, digest string) (apikey.Key, bool) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	k, err := a.resolve(ctx, id, digest)
	if errors.Is(err, mongo.ErrNoDocuments) {
		deny(c, 401)
		return k, false
	}
	if err != nil {
		deny(c, 503)
		return k, false
	}
	return k, true
}

type KeyRequest struct {
	APIKey string `json:"apiKey" binding:"required"`
}

type KeyResponse struct {
	Code int `json:"code"`
	Data struct {
		UserID      string `json:"userId"`
		AccessToken string `json:"accessToken"`
		ExpiresIn   int    `json:"expiresIn"`
	} `json:"data"`
}

// exchange godoc
// @Summary 使用个人 API Key 获取受限 JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body KeyRequest true "API Key"
// @Success 200 {object} KeyResponse
// @Router /api/auth/token [post]
func (a *keyAuth) exchange(c *gin.Context) {
	if a == nil {
		deny(c, 404)
		return
	}
	select {
	case a.slots <- struct{}{}:
		time.AfterFunc(time.Minute, func() { <-a.slots })
	default:
		deny(c, 429)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	var req KeyRequest
	if c.ShouldBindJSON(&req) != nil || len(req.APIKey) != 51 || !strings.HasPrefix(req.APIKey, "mp_live_") {
		deny(c, 401)
		return
	}
	k, ok := a.lookup(c, primitive.NilObjectID, apikey.Digest(req.APIKey))
	if !ok {
		return
	}
	now := time.Now()
	end := now.Add(lifetime)
	if k.Expires != nil && k.Expires.Before(end) {
		end = *k.Expires
	}
	claims := apiClaims{jwt.RegisteredClaims{Issuer: issuer, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(end)}, k.UserID, k.ID, k.Scopes}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.secret)
	if err != nil {
		deny(c, 500)
		return
	}
	var resp KeyResponse
	resp.Data.UserID = k.UserID
	resp.Data.ExpiresIn = int(end.Unix() - now.Unix())
	resp.Data.AccessToken = raw
	c.Header("Cache-Control", "no-store")
	log.Printf("api exchange user=%s key=%s", k.UserID, k.ID.Hex())
	c.JSON(200, resp)
}

func (a *keyAuth) guard(c *gin.Context) {
	raw := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	if raw == "" {
		return
	}
	// The unverified issuer only selects a verifier. Ordinary handlers still
	// require the independent WeChat signature for every other token.
	var hint jwt.RegisteredClaims
	if _, _, err := jwt.NewParser().ParseUnverified(raw, &hint); err != nil || hint.Issuer != issuer {
		return
	}

	var claims apiClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return a.secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(issuer), jwt.WithExpirationRequired())
	if err != nil || claims.KeyID.IsZero() || claims.UserID == "" {
		deny(c, 401)
		return
	}
	defer func() {
		log.Printf("api user=%s key=%s method=%s route=%s proposal=%q status=%d", claims.UserID, claims.KeyID.Hex(), c.Request.Method, c.FullPath(), c.Param("proposalId"), c.Writer.Status())
	}()
	scope := scopeFor(c.Request.Method, c.FullPath())
	if scope == "" || !slices.Contains(claims.Scopes, scope) {
		deny(c, 403)
		return
	}
	k, ok := a.lookup(c, claims.KeyID, "")
	if !ok {
		return
	}
	if k.UserID != claims.UserID || !slices.Contains(k.Scopes, scope) {
		deny(c, 403)
		return
	}
	token.SetAPIUser(c, k.UserID)
	c.Next()
}
