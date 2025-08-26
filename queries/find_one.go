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

type FindOneQuery[T any] struct {
	basequery
	filter *builders.FilterBuilder
	opts   *options.FindOneOptionsBuilder
}

func FindOne[T any](coll *mongo.Collection, hook *hooks.HookManager) *FindOneQuery[T] {
	return &FindOneQuery[T]{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		opts:   options.FindOne(),
	}
}

func (q *FindOneQuery[T]) GetFilter() any {
	return q.filter.Build()
}

// FilterBuilder methods

func (q *FindOneQuery[T]) Where(condition bson.M) *FindOneQuery[T] {
	q.filter.Where(condition)
	return q
}

func (q *FindOneQuery[T]) And(conditions bson.A) *FindOneQuery[T] {
	q.filter.And(conditions)
	return q
}

func (q *FindOneQuery[T]) Or(conditions bson.A) *FindOneQuery[T] {
	q.filter.Or(conditions)
	return q
}

func (q *FindOneQuery[T]) Nor(conditions bson.A) *FindOneQuery[T] {
	q.filter.Nor(conditions)
	return q
}

func (q *FindOneQuery[T]) Equals(key string, value any) *FindOneQuery[T] {
	q.filter.Equals(key, value)
	return q
}

func (q *FindOneQuery[T]) Not(key string, value any) *FindOneQuery[T] {
	q.filter.Not(key, value)
	return q
}

func (q *FindOneQuery[T]) GreaterThan(key string, value any) *FindOneQuery[T] {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *FindOneQuery[T]) GreaterThanOrEqual(key string, value any) *FindOneQuery[T] {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *FindOneQuery[T]) LessThan(key string, value any) *FindOneQuery[T] {
	q.filter.LessThan(key, value)
	return q
}

func (q *FindOneQuery[T]) LessThanOrEqual(key string, value any) *FindOneQuery[T] {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *FindOneQuery[T]) In(key string, value bson.A) *FindOneQuery[T] {
	q.filter.In(key, value)
	return q
}

func (q *FindOneQuery[T]) NotIn(key string, value bson.A) *FindOneQuery[T] {
	q.filter.NotIn(key, value)
	return q
}

func (q *FindOneQuery[T]) All(key string, value bson.A) *FindOneQuery[T] {
	q.filter.All(key, value)
	return q
}

func (q *FindOneQuery[T]) Exists(key string, value bool) *FindOneQuery[T] {
	q.filter.Exists(key, value)
	return q
}

func (q *FindOneQuery[T]) Regex(key string, regex bson.Regex) *FindOneQuery[T] {
	q.filter.Regex(key, regex)
	return q
}

// FindOneOptionsBuilder methods

func (q *FindOneQuery[T]) Skip(skip int64) *FindOneQuery[T] {
	q.opts.SetSkip(skip)
	return q
}

func (q *FindOneQuery[T]) Sort(sort bson.D) *FindOneQuery[T] {
	q.opts.SetSort(sort)
	return q
}

func (q *FindOneQuery[T]) Project(projection bson.D) *FindOneQuery[T] {
	q.opts.SetProjection(projection)
	return q
}

func (q *FindOneQuery[T]) Collation(collation *options.Collation) *FindOneQuery[T] {
	q.opts.SetCollation(collation)
	return q
}

func (q *FindOneQuery[T]) Hint(hint any) *FindOneQuery[T] {
	q.opts.SetHint(hint)
	return q
}

func (q *FindOneQuery[T]) AllowPartialResults(allow bool) *FindOneQuery[T] {
	q.opts.SetAllowPartialResults(allow)
	return q
}

func (q *FindOneQuery[T]) Comment(comment string) *FindOneQuery[T] {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *FindOneQuery[T]) Exec(ctx context.Context) (*T, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventFindOne, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	var doc T
	err = q.coll.FindOne(ctx, q.filter.Build(), q.opts).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventFindOne, ctx, q, &doc)
		if err != nil {
			return nil, err
		}
	}

	return &doc, nil
}

func (q *FindOneQuery[T]) SingleResult(ctx context.Context) *mongo.SingleResult {
	return q.coll.FindOne(ctx, q.filter.Build(), q.opts)
}
