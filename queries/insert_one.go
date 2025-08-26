package queries

import (
	"context"
	"reflect"

	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type InsertOneQuery[T any] struct {
	basequery
	doc  *T
	opts *options.InsertOneOptionsBuilder
}

func InsertOne[T any](coll *mongo.Collection, hook *hooks.HookManager) *InsertOneQuery[T] {
	return &InsertOneQuery[T]{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		opts: options.InsertOne(),
	}
}

// Document methods
func (q *InsertOneQuery[T]) GetDocument() *T {
	return q.doc
}

func (q *InsertOneQuery[T]) SetDocument(doc *T) *InsertOneQuery[T] {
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

	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventInsertOne, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	result, err := q.coll.InsertOne(ctx, q.doc, q.opts)
	if err != nil {
		return result, err
	}

	// Automatically set the ID field if it exists and is settable
	if result.InsertedID != nil {
		q.setIDField(result.InsertedID)
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventInsertOne, ctx, q, q.doc)
		if err != nil {
			return nil, err
		}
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
