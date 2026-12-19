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
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/apikey"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/util/token"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func TestAPIKey(t *testing.T) {
	raw := "mp_live_" + strings.Repeat("a", 43)
	k := apikey.Key{ID: primitive.NewObjectID(), UserID: "admin", Scopes: []string{apikey.Read, apikey.Review}, Enabled: true}
	a := &keyAuth{[]byte(strings.Repeat("z", 32)), func(_ context.Context, id primitive.ObjectID, digest string) (apikey.Key, error) {
		if !k.Enabled || (id.IsZero() && digest != apikey.Digest(raw)) || (!id.IsZero() && id != k.ID) {
			return apikey.Key{}, mongo.ErrNoDocuments
		}
		return k, nil
	}, make(chan struct{}, 2)}
	r := gin.New()
	r.Use(a.guard)
	r.POST("/api/auth/token", a.exchange)
	ok := func(c *gin.Context) {
		if token.GetUserID(c) != "admin" {
			t.Error("wrong identity")
		}
		c.Status(204)
	}
	r.GET("/api/proposal/pending", ok)
	r.POST("/api/proposal/:proposalId/approve", ok)
	r.POST("/api/proposal/:proposalId/delete", ok)
	r.GET("/other", func(c *gin.Context) { c.Status(204) })
	call := func(method, path, bearer, body string, want int) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", path, w.Code, want)
		}
		return w.Body.Bytes()
	}
	const login = "/api/auth/token"
	const pending = "/api/proposal/pending"
	var resp KeyResponse
	body := `{"apiKey":"` + raw + `"}`
	call("POST", login, "", strings.Replace(body, "aaaa", "bbbb", 1), 401)
	if err := json.Unmarshal(call("POST", login, "", body, 200), &resp); err != nil || resp.Data.ExpiresIn != 1800 || resp.Data.UserID != "admin" {
		t.Fatal("exchange failed")
	}
	call("POST", login, "", body, 429)
	bearer := resp.Data.AccessToken
	call("GET", pending, bearer, "", 204)
	call("POST", "/api/proposal/1/approve", bearer, "", 204)
	call("GET", "/other", bearer, "", 403)
	call("POST", "/api/proposal/1/delete", bearer, "", 403)
	call("GET", pending, bearer+"x", "", 401)
	expired, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, apiClaims{jwt.RegisteredClaims{Issuer: issuer, ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}, k.UserID, k.ID, k.Scopes}).SignedString(a.secret)
	call("GET", pending, expired, "", 401)
	k.Scopes = []string{apikey.Delete}
	call("GET", pending, bearer, "", 403)
	call("POST", "/api/proposal/1/delete", bearer, "", 403)
	k.Enabled = false
	call("GET", pending, bearer, "", 401)
	normal, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Issuer: "meowpick-auth"}).SignedString([]byte("app"))
	call("GET", "/other", normal, "", 204)
}
