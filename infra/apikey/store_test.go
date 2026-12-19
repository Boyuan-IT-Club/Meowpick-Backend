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
	"errors"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func TestKeyLifecycle(t *testing.T) {
	uri := os.Getenv("MEOWPICK_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set MEOWPICK_TEST_MONGO_URI for isolated MongoDB tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s, err := Open(ctx, uri, "mp_key_test_"+primitive.NewObjectID().Hex())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	defer s.db.Drop(ctx)
	users := s.db.Collection("user")
	if _, err = users.InsertOne(ctx, bson.M{"_id": "123", "username": "test", "admin": true}); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Create(ctx, "test", "other", "client", []string{Read}, 0); !errors.Is(err, mongo.ErrNoDocuments) {
		t.Fatal("wrong identity accepted", err)
	}
	k, raw, err := s.Create(ctx, "test", "123", "client", []string{Read}, 0)
	if err != nil || len(raw) != 51 || k.Hash != Digest(raw) {
		t.Fatal("create", err)
	}
	if _, err = s.Resolve(ctx, primitive.NilObjectID, Digest(raw)); err != nil {
		t.Fatal(err)
	}
	keys, err := s.List(ctx)
	if err != nil || len(keys) != 1 || keys[0].Hash != "" || keys[0].Used == nil {
		t.Fatal("list", err)
	}
	if err = s.Change(ctx, k.ID, []string{Review}); err != nil {
		t.Fatal(err)
	}
	if live, e := s.Resolve(ctx, k.ID, ""); e != nil || live.Scopes[0] != Review {
		t.Fatal("update", e)
	}
	expired, _, err := s.Create(ctx, "test", "", "expired", []string{Read}, time.Nanosecond)
	if err != nil {
		t.Fatal(err)
	}
	checkDenied := func(id primitive.ObjectID) {
		t.Helper()
		if _, e := s.Resolve(ctx, id, ""); !errors.Is(e, mongo.ErrNoDocuments) {
			t.Fatal("expected denial", e)
		}
	}
	checkDenied(expired.ID)
	if err = s.Change(ctx, k.ID, nil); err != nil {
		t.Fatal(err)
	}
	checkDenied(k.ID)
	other, _, err := s.Create(ctx, "test", "", "second", []string{Read}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = users.UpdateOne(ctx, bson.M{"_id": "123"}, bson.M{"$set": bson.M{"admin": false}}); err != nil {
		t.Fatal(err)
	}
	checkDenied(other.ID)
}
