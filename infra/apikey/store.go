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

package apikey

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	Read   = "proposal:read"
	Review = "proposal:review"
	Delete = "proposal:delete"
)

type Key struct {
	ID      primitive.ObjectID `bson:"_id" json:"id"`
	UserID  string             `bson:"userId" json:"userId"`
	Name    string             `bson:"name" json:"name"`
	Hash    string             `bson:"keyHash" json:"-"`
	Scopes  []string           `bson:"scopes" json:"scopes"`
	Enabled bool               `bson:"enabled" json:"enabled"`
	Created time.Time          `bson:"createdAt" json:"createdAt"`
	Used    *time.Time         `bson:"lastUsedAt" json:"lastUsedAt"`
	Expires *time.Time         `bson:"expiresAt" json:"expiresAt"`
}

func Digest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type Store struct {
	db   *mongo.Database
	keys *mongo.Collection
}

func Open(ctx context.Context, uri, db string) (*Store, error) {
	if uri == "" || db == "" {
		return nil, errors.New("missing MongoDB URI or database")
	}
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	s := &Store{client.Database(db), client.Database(db).Collection("apikeys")}
	_, err = s.keys.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "keyHash", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "createdAt", Value: -1}}},
	})
	if err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() { _ = s.db.Client().Disconnect(context.Background()) }

func (s *Store) Create(ctx context.Context, username, uid, name string, scopes []string, ttl time.Duration) (Key, string, error) {
	var u struct {
		ID string `bson:"_id"`
	}
	filter := bson.M{"username": username, "admin": true}
	if uid != "" {
		filter["_id"] = uid
	}
	err := s.db.Collection("user").FindOne(ctx, filter, options.FindOne().SetProjection(bson.M{"_id": 1})).Decode(&u)
	if err != nil {
		return Key{}, "", err
	}
	var b [32]byte
	if _, err = rand.Read(b[:]); err != nil {
		return Key{}, "", err
	}
	raw := "mp_live_" + base64.RawURLEncoding.EncodeToString(b[:])
	k := Key{ID: primitive.NewObjectID(), UserID: u.ID, Name: name, Scopes: scopes, Enabled: true, Created: time.Now(), Hash: Digest(raw)}
	if ttl > 0 {
		end := k.Created.Add(ttl)
		k.Expires = &end
	}
	if _, err = s.keys.InsertOne(ctx, k); err != nil {
		return Key{}, "", err
	}
	return k, raw, nil
}

func (s *Store) List(ctx context.Context) ([]Key, error) {
	cur, err := s.keys.Find(ctx, bson.M{}, options.Find().SetProjection(bson.M{"keyHash": 0}))
	if err != nil {
		return nil, err
	}
	out := []Key{}
	err = cur.All(ctx, &out)
	return out, err
}

// A nil scope list permanently revokes the key.
func (s *Store) Change(ctx context.Context, id primitive.ObjectID, scopes []string) error {
	set := bson.M{"enabled": false}
	if scopes != nil {
		set = bson.M{"scopes": scopes}
	}
	r, err := s.keys.UpdateOne(ctx, bson.M{"_id": id, "enabled": true}, bson.M{"$set": set})
	if err == nil && r.MatchedCount != 1 {
		return mongo.ErrNoDocuments
	}
	return err
}

// Resolve looks up a digest during exchange or a signed key ID during API calls.
func (s *Store) Resolve(ctx context.Context, id primitive.ObjectID, digest string) (Key, error) {
	filter := bson.M{"enabled": true, "$or": bson.A{bson.M{"expiresAt": nil}, bson.M{"expiresAt": bson.M{"$gt": time.Now()}}}}
	if id.IsZero() {
		filter["keyHash"] = digest
	} else {
		filter["_id"] = id
	}
	var k Key
	err := s.keys.FindOne(ctx, filter).Decode(&k)
	if err != nil {
		return Key{}, err
	}
	err = s.db.Collection("user").FindOne(ctx, bson.M{"_id": k.UserID, "admin": true}, options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if err != nil {
		return Key{}, err
	}
	if id.IsZero() {
		_, err = s.keys.UpdateOne(ctx, bson.M{"_id": k.ID}, bson.M{"$currentDate": bson.M{"lastUsedAt": true}})
	}
	return k, err
}
