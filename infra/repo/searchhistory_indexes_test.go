// Copyright 2025 Boyuan-IT-Club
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

package repo

import (
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func TestSearchHistoryIndexes(t *testing.T) {
	want := map[string]bson.D{
		"idx_searchhistory_user_id_created_at": {{Key: "userId", Value: 1}, {Key: "createdAt", Value: -1}},
		"idx_searchhistory_user_id_query":      {{Key: "userId", Value: 1}, {Key: "query", Value: 1}},
	}
	for _, index := range searchHistoryIndexes() {
		name := *index.Options.Name
		if !reflect.DeepEqual(want[name], index.Keys) || index.Options.Unique != nil {
			t.Fatalf("unexpected index %s: %+v", name, index)
		}
		delete(want, name)
	}
	if len(want) > 0 {
		t.Fatalf("missing indexes: %v", want)
	}
}
