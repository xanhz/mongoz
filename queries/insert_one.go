package queries

import (
	"context"
	"reflect"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type InsertOneQuery[T any] struct {
	coll *mongo.Collection
	doc  *T
	opts *options.InsertOneOptionsBuilder
}

func InsertOne[T any](coll *mongo.Collection) *InsertOneQuery[T] {
	return &InsertOneQuery[T]{
		coll: coll,
		opts: options.InsertOne(),
	}
}

// Document methods

func (q *InsertOneQuery[T]) Document(doc *T) *InsertOneQuery[T] {
	q.doc = doc
	return q
}

// InsertOneOptionsBuilder methods

func (q *InsertOneQuery[T]) BypassDocumentValidation(bypass bool) *InsertOneQuery[T] {
	q.opts.SetBypassDocumentValidation(bypass)
	return q
}

func (q *InsertOneQuery[T]) Comment(comment string) *InsertOneQuery[T] {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *InsertOneQuery[T]) Exec(ctx context.Context) (*mongo.InsertOneResult, error) {
	if q.doc == nil {
		return nil, mongo.ErrNilDocument
	}

	result, err := q.coll.InsertOne(ctx, q.doc, q.opts)
	if err != nil {
		return result, err
	}

	// Automatically set the ID field if it exists and is settable
	if result.InsertedID != nil {
		q.setIDField(result.InsertedID)
	}

	return result, nil
}

// Helper method to set ID field using reflection
func (q *InsertOneQuery[T]) setIDField(insertedID any) {
	if q.doc == nil {
		return
	}

	v := reflect.ValueOf(q.doc).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Name == "ID" || field.Tag.Get("bson") == "_id" || field.Tag.Get("bson") == "_id,omitempty" {
			f := v.Field(i)
			if f.CanSet() {
				idVal := reflect.ValueOf(insertedID)
				if idVal.Type().AssignableTo(f.Type()) {
					f.Set(idVal)
				}
			}
			break
		}
	}
}
