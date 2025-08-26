package queries

import (
	"context"
	"reflect"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type InsertManyQuery[T any] struct {
	coll *mongo.Collection
	docs []*T
	opts *options.InsertManyOptionsBuilder
}

func InsertMany[T any](coll *mongo.Collection) *InsertManyQuery[T] {
	return &InsertManyQuery[T]{
		coll: coll,
		docs: make([]*T, 0),
		opts: options.InsertMany(),
	}
}

// Document methods

func (q *InsertManyQuery[T]) Documents(docs []*T) *InsertManyQuery[T] {
	q.docs = docs
	return q
}

func (q *InsertManyQuery[T]) Document(doc *T) *InsertManyQuery[T] {
	q.docs = append(q.docs, doc)
	return q
}

func (q *InsertManyQuery[T]) AddDocuments(docs ...*T) *InsertManyQuery[T] {
	q.docs = append(q.docs, docs...)
	return q
}

// InsertManyOptionsBuilder methods

func (q *InsertManyQuery[T]) Ordered(ordered bool) *InsertManyQuery[T] {
	q.opts.SetOrdered(ordered)
	return q
}

func (q *InsertManyQuery[T]) BypassDocumentValidation(bypass bool) *InsertManyQuery[T] {
	q.opts.SetBypassDocumentValidation(bypass)
	return q
}

func (q *InsertManyQuery[T]) Comment(comment string) *InsertManyQuery[T] {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *InsertManyQuery[T]) Exec(ctx context.Context) (*mongo.InsertManyResult, error) {
	if len(q.docs) == 0 {
		return nil, mongo.ErrEmptySlice
	}

	// Convert to []interface{} for MongoDB driver
	docs := make([]interface{}, len(q.docs))
	for i, doc := range q.docs {
		docs[i] = doc
	}

	result, err := q.coll.InsertMany(ctx, docs, q.opts)
	if err != nil {
		return result, err
	}

	// Automatically set ID fields if they exist and are settable
	q.setIDFields(result.InsertedIDs)

	return result, nil
}

// Helper method to set ID fields using reflection
func (q *InsertManyQuery[T]) setIDFields(insertedIDs []any) {
	if len(insertedIDs) != len(q.docs) {
		return
	}

	for i, insertedID := range insertedIDs {
		if insertedID == nil || i >= len(q.docs) {
			continue
		}

		doc := q.docs[i]
		if doc == nil {
			continue
		}

		v := reflect.ValueOf(doc).Elem()
		t := v.Type()

		for j := 0; j < t.NumField(); j++ {
			field := t.Field(j)
			if field.Name == "ID" || field.Tag.Get("bson") == "_id" || field.Tag.Get("bson") == "_id,omitempty" {
				f := v.Field(j)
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
}

// Helper methods

func (q *InsertManyQuery[T]) Count() int {
	return len(q.docs)
}

func (q *InsertManyQuery[T]) GetDocuments() []*T {
	return q.docs
}
