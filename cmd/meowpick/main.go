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

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/apikey"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func fail(msg string) { fmt.Fprintln(os.Stderr, msg); os.Exit(1) }

func main() {
	if len(os.Args) < 3 || os.Args[1] != "apikey" {
		fail("meowpick apikey create|list|update|revoke")
	}
	op := os.Args[2]
	args := os.Args[3:]
	var id primitive.ObjectID
	if op == "update" || op == "revoke" {
		if len(args) == 0 {
			fail("missing key ID")
		}
		var err error
		id, err = primitive.ObjectIDFromHex(args[0])
		if err != nil {
			fail("invalid key ID")
		}
		args = args[1:]
	} else if op != "create" && op != "list" {
		fail("unknown command")
	}
	f := flag.NewFlagSet(op, flag.ExitOnError)
	var username, uid, name, scope string
	var ttl time.Duration
	if op == "create" {
		f.StringVar(&username, "username", "", "exact administrator username")
		f.StringVar(&uid, "user-id", "", "also require this immutable user ID")
		f.StringVar(&name, "name", "", "application name")
		f.DurationVar(&ttl, "ttl", 0, "validity, e.g. 720h; 0 means no expiry")
	}
	var scopes []string
	if op == "create" || op == "update" {
		f.StringVar(&scope, "scopes", "", "comma-separated scopes")
	}
	f.Parse(args)
	if f.NArg() != 0 {
		fail("unexpected arguments")
	}
	if op == "create" && (username == "" || strings.TrimSpace(name) == "" || ttl < 0) {
		fail("require username, name and nonnegative ttl")
	}
	if op == "create" || op == "update" {
		scopes = strings.Split(scope, ",")
		for _, v := range scopes {
			switch v {
			case apikey.Read, apikey.Review, apikey.Delete:
			default:
				fail("invalid or missing scope")
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	s, err := apikey.Open(ctx, os.Getenv("MEOWPICK_MONGO_URI"), os.Getenv("MEOWPICK_MONGO_DB"))
	if err != nil {
		fail("cannot open MongoDB or initialize indexes")
	}
	defer s.Close()
	enc := json.NewEncoder(os.Stdout)
	switch op {
	case "create":
		k, raw, e := s.Create(ctx, username, uid, name, scopes, ttl)
		if e != nil {
			fail("cannot create key; verify administrator identity and database access")
		}
		err = enc.Encode(map[string]any{"key": k, "apiKey": raw})
	case "list":
		keys, e := s.List(ctx)
		if e != nil {
			fail("cannot list keys")
		}
		err = enc.Encode(keys)
	default:
		err = s.Change(ctx, id, scopes)
	}
	if err != nil {
		fail("operation failed; check key ID, status and database access")
	}
}
