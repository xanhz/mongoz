package queries

import (
	"context"
	"time"

	"github.com/xanhz/mongoz/builders"
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type FindQuery[T any] struct {
	basequery
	filter *builders.FilterBuilder
	opts   *options.FindOptionsBuilder
}

func Find[T any](coll *mongo.Collection, hook *hooks.HookManager) *FindQuery[T] {
	return &FindQuery[T]{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		opts:   options.Find(),
	}
}

func (q *FindQuery[T]) GetFilter() any {
	return q.filter.Build()
}

// FilterBuilder methods

func (q *FindQuery[T]) Where(condition bson.M) *FindQuery[T] {
	q.filter.Where(condition)
	return q
}

func (q *FindQuery[T]) And(conditions bson.A) *FindQuery[T] {
	q.filter.And(conditions)
	return q
}

func (q *FindQuery[T]) Or(conditions bson.A) *FindQuery[T] {
	q.filter.Or(conditions)
	return q
}

func (q *FindQuery[T]) Nor(conditions bson.A) *FindQuery[T] {
	q.filter.Nor(conditions)
	return q
}

func (q *FindQuery[T]) Equals(key string, value any) *FindQuery[T] {
	q.filter.Equals(key, value)
	return q
}

func (q *FindQuery[T]) Not(key string, value any) *FindQuery[T] {
	q.filter.Not(key, value)
	return q
}

func (q *FindQuery[T]) GreaterThan(key string, value any) *FindQuery[T] {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *FindQuery[T]) GreaterThanOrEqual(key string, value any) *FindQuery[T] {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *FindQuery[T]) LessThan(key string, value any) *FindQuery[T] {
	q.filter.LessThan(key, value)
	return q
}

func (q *FindQuery[T]) LessThanOrEqual(key string, value any) *FindQuery[T] {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *FindQuery[T]) In(key string, value bson.A) *FindQuery[T] {
	q.filter.In(key, value)
	return q
}

func (q *FindQuery[T]) NotIn(key string, value bson.A) *FindQuery[T] {
	q.filter.NotIn(key, value)
	return q
}

func (q *FindQuery[T]) All(key string, value bson.A) *FindQuery[T] {
	q.filter.All(key, value)
	return q
}

func (q *FindQuery[T]) Exists(key string, value bool) *FindQuery[T] {
	q.filter.Exists(key, value)
	return q
}

func (q *FindQuery[T]) Regex(key string, regex bson.Regex) *FindQuery[T] {
	q.filter.Regex(key, regex)
	return q
}

// FindOptionsBuilder methods

func (q *FindQuery[T]) Limit(limit int64) *FindQuery[T] {
	q.opts.SetLimit(limit)
	return q
}

func (q *FindQuery[T]) Skip(skip int64) *FindQuery[T] {
	q.opts.SetSkip(skip)
	return q
}

func (q *FindQuery[T]) Sort(sort bson.D) *FindQuery[T] {
	q.opts.SetSort(sort)
	return q
}

func (q *FindQuery[T]) Project(projection bson.D) *FindQuery[T] {
	q.opts.SetProjection(projection)
	return q
}

func (q *FindQuery[T]) BatchSize(batchSize int32) *FindQuery[T] {
	q.opts.SetBatchSize(batchSize)
	return q
}

func (q *FindQuery[T]) MaxAwaitTime(maxAwaitTime time.Duration) *FindQuery[T] {
	q.opts.SetMaxAwaitTime(maxAwaitTime)
	return q
}

func (q *FindQuery[T]) Collation(collation *options.Collation) *FindQuery[T] {
	q.opts.SetCollation(collation)
	return q
}

func (q *FindQuery[T]) Hint(hint any) *FindQuery[T] {
	q.opts.SetHint(hint)
	return q
}

func (q *FindQuery[T]) AllowDiskUse(allow bool) *FindQuery[T] {
	q.opts.SetAllowDiskUse(allow)
	return q
}

func (q *FindQuery[T]) AllowPartialResults(allow bool) *FindQuery[T] {
	q.opts.SetAllowPartialResults(allow)
	return q
}

func (q *FindQuery[T]) Comment(comment string) *FindQuery[T] {
	q.opts.SetComment(comment)
	return q
}

func (q *FindQuery[T]) NoCursorTimeout(noCursorTimeout bool) *FindQuery[T] {
	q.opts.SetNoCursorTimeout(noCursorTimeout)
	return q
}

// Execute methods

func (q *FindQuery[T]) Exec(ctx context.Context) ([]*T, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventFind, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	cursor, err := q.coll.Find(ctx, q.filter.Build(), q.opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	docs := make([]*T, 0)
	for cursor.Next(ctx) {
		var doc T
		err = cursor.Decode(&doc)
		if err != nil {
			return nil, err
		}
		docs = append(docs, &doc)
	}
	err = cursor.Err()
	if err != nil {
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventFind, ctx, q, docs)
		if err != nil {
			return nil, err
		}
	}

	return docs, nil
}

func (q *FindQuery[T]) Cursor(ctx context.Context) (*mongo.Cursor, error) {
	return q.coll.Find(ctx, q.filter.Build(), q.opts)
}
