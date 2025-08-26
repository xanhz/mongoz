package queries

import (
	"context"
	"errors"

	"github.com/xanhz/mongoz/builders"
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type FindOneAndDeleteQuery[T any] struct {
	basequery
	filter *builders.FilterBuilder
	opts   *options.FindOneAndDeleteOptionsBuilder
}

func FindOneAndDelete[T any](coll *mongo.Collection, hook *hooks.HookManager) *FindOneAndDeleteQuery[T] {
	return &FindOneAndDeleteQuery[T]{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		opts:   options.FindOneAndDelete(),
	}
}

func (q *FindOneAndDeleteQuery[T]) GetFilter() any {
	return q.filter.Build()
}

// FilterBuilder methods

func (q *FindOneAndDeleteQuery[T]) Where(condition bson.M) *FindOneAndDeleteQuery[T] {
	q.filter.Where(condition)
	return q
}

func (q *FindOneAndDeleteQuery[T]) And(conditions bson.A) *FindOneAndDeleteQuery[T] {
	q.filter.And(conditions)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Or(conditions bson.A) *FindOneAndDeleteQuery[T] {
	q.filter.Or(conditions)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Nor(conditions bson.A) *FindOneAndDeleteQuery[T] {
	q.filter.Nor(conditions)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Equals(key string, value any) *FindOneAndDeleteQuery[T] {
	q.filter.Equals(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Not(key string, value any) *FindOneAndDeleteQuery[T] {
	q.filter.Not(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) GreaterThan(key string, value any) *FindOneAndDeleteQuery[T] {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) GreaterThanOrEqual(key string, value any) *FindOneAndDeleteQuery[T] {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) LessThan(key string, value any) *FindOneAndDeleteQuery[T] {
	q.filter.LessThan(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) LessThanOrEqual(key string, value any) *FindOneAndDeleteQuery[T] {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) In(key string, value bson.A) *FindOneAndDeleteQuery[T] {
	q.filter.In(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) NotIn(key string, value bson.A) *FindOneAndDeleteQuery[T] {
	q.filter.NotIn(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) All(key string, value bson.A) *FindOneAndDeleteQuery[T] {
	q.filter.All(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Exists(key string, value bool) *FindOneAndDeleteQuery[T] {
	q.filter.Exists(key, value)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Regex(key string, regex bson.Regex) *FindOneAndDeleteQuery[T] {
	q.filter.Regex(key, regex)
	return q
}

// FindOneAndDeleteOptionsBuilder methods

func (q *FindOneAndDeleteQuery[T]) Sort(sort bson.D) *FindOneAndDeleteQuery[T] {
	q.opts.SetSort(sort)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Project(projection bson.D) *FindOneAndDeleteQuery[T] {
	q.opts.SetProjection(projection)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Collation(collation *options.Collation) *FindOneAndDeleteQuery[T] {
	q.opts.SetCollation(collation)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Hint(hint any) *FindOneAndDeleteQuery[T] {
	q.opts.SetHint(hint)
	return q
}

func (q *FindOneAndDeleteQuery[T]) Comment(comment string) *FindOneAndDeleteQuery[T] {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *FindOneAndDeleteQuery[T]) Exec(ctx context.Context) (*T, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventFindOneAndDelete, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	var doc T
	err = q.coll.FindOneAndDelete(ctx, q.filter.Build(), q.opts).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventFindOneAndDelete, ctx, q, &doc)
		if err != nil {
			return nil, err
		}
	}

	return &doc, nil
}

func (q *FindOneAndDeleteQuery[T]) SingleResult(ctx context.Context) *mongo.SingleResult {
	return q.coll.FindOneAndDelete(ctx, q.filter.Build(), q.opts)
}
