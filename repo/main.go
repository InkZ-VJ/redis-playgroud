package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/rueidis"
	"github.com/redis/rueidis/om"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Example struct {
	Key  string    `json:"key" redis:",key"`   // the redis:",key" is required to indicate which field is the ULID key
	Ver  int64     `json:"ver" redis:",ver"`   // the redis:",ver" is required to do optimistic locking to prevent lost update
	ExAt time.Time `json:"exat" redis:",exat"` // the redis:",exat" is optional for setting record expiry with unix timestamp
	// Data Data      `json:"data"`
	Data
}

type Data struct {
	Name        string `json:"name"`
	Str         string `json:"str"`
	Description string `json:"description"`
	UserID      string `json:"uid"`
}

func main() {
	ctx := context.Background()
	c, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{"127.0.0.1:6379"}})
	if err != nil {
		panic(err)
	}
	// create the repo with NewHashRepository or NewJSONRepository
	repo := om.NewJSONRepository("test-json", Example{}, c, om.WithIndexName("uid"))

	if _, ok := repo.(*om.JSONRepository[Example]); ok {
		repo.CreateIndex(ctx, func(schema om.FtCreateSchema) rueidis.Completed {
			return schema.FieldName("$.uid").As("uid").Tag().Build() // the FieldName of a JSON index should be a JSON path syntax
		})
	}

	exp := repo.NewEntity()
	uid := bson.NewObjectID().Hex()
	exp.Key = uid
	exp.Str = "no expired"
	exp.Name = "name-1"
	exp.Description = "ratsine"
	exp.UserID = uid
	exp.ExAt = time.Now().Add(2 * time.Minute)
	// exp.ExAt = time.Now().Add(5 * time.Minute)
	fmt.Println(exp.Key) // output 01FNH4FCXV9JTB9WTVFAAKGSYB
	repo.Save(ctx, exp)  // success

	exp2, _ := repo.FetchCache(ctx, exp.Key, time.Second*5)
	fmt.Println(exp2.Str) // output "mystr", which is equal to exp.Str

	fmt.Printf("\nSearching for records with UserID: %s\n", uid)
	n, records, err := repo.Search(ctx, func(search om.FtSearchIndex) rueidis.Completed {
		// The query targets the index alias 'uid' and uses a parameter '$uid' for the value.
		// comp := search.Query("@uid:{$uid}").Params
		cmp := search.Query("@uid:{$uid}").
			Params().
			Nargs(2).
			NameValue().
			NameValue("uid", uid).
			Dialect(2).
			Build()

		return cmp
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("\nFound a total of %d matching records.\n\n", n)

	for _, v := range records {
		jsonData, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(jsonData))
	}
}
