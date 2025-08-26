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

type FindOneAndUpdateQuery[T any] struct {
	basequery
	filter *builders.FilterBuilder
	update *builders.UpdateBuilder
	opts   *options.FindOneAndUpdateOptionsBuilder
}

func FindOneAndUpdate[T any](coll *mongo.Collection, hook *hooks.HookManager) *FindOneAndUpdateQuery[T] {
	return &FindOneAndUpdateQuery[T]{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		update: builders.Update(),
		opts:   options.FindOneAndUpdate(),
	}
}

func (q *FindOneAndUpdateQuery[T]) GetFilter() any {
	return q.filter.Build()
}

// FilterBuilder methods

func (q *FindOneAndUpdateQuery[T]) Where(condition bson.M) *FindOneAndUpdateQuery[T] {
	q.filter.Where(condition)
	return q
}

func (q *FindOneAndUpdateQuery[T]) And(conditions bson.A) *FindOneAndUpdateQuery[T] {
	q.filter.And(conditions)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Or(conditions bson.A) *FindOneAndUpdateQuery[T] {
	q.filter.Or(conditions)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Nor(conditions bson.A) *FindOneAndUpdateQuery[T] {
	q.filter.Nor(conditions)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Equals(key string, value any) *FindOneAndUpdateQuery[T] {
	q.filter.Equals(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Not(key string, value any) *FindOneAndUpdateQuery[T] {
	q.filter.Not(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) GreaterThan(key string, value any) *FindOneAndUpdateQuery[T] {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) GreaterThanOrEqual(key string, value any) *FindOneAndUpdateQuery[T] {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) LessThan(key string, value any) *FindOneAndUpdateQuery[T] {
	q.filter.LessThan(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) LessThanOrEqual(key string, value any) *FindOneAndUpdateQuery[T] {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) In(key string, value bson.A) *FindOneAndUpdateQuery[T] {
	q.filter.In(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) NotIn(key string, value bson.A) *FindOneAndUpdateQuery[T] {
	q.filter.NotIn(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) All(key string, value bson.A) *FindOneAndUpdateQuery[T] {
	q.filter.All(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Exists(key string, value bool) *FindOneAndUpdateQuery[T] {
	q.filter.Exists(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Regex(key string, regex bson.Regex) *FindOneAndUpdateQuery[T] {
	q.filter.Regex(key, regex)
	return q
}

// Update methods

func (q *FindOneAndUpdateQuery[T]) Set(key string, value any) *FindOneAndUpdateQuery[T] {
	q.update.Set(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) SetFields(fields bson.M) *FindOneAndUpdateQuery[T] {
	q.update.SetFields(fields)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Unset(key string) *FindOneAndUpdateQuery[T] {
	q.update.Unset(key)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Inc(key string, value any) *FindOneAndUpdateQuery[T] {
	q.update.Inc(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Push(key string, value any) *FindOneAndUpdateQuery[T] {
	q.update.Push(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Pull(key string, value any) *FindOneAndUpdateQuery[T] {
	q.update.Pull(key, value)
	return q
}

func (q *FindOneAndUpdateQuery[T]) UpdateDoc(update bson.M) *FindOneAndUpdateQuery[T] {
	q.update.UpdateDoc(update)
	return q
}

// FindOneAndUpdateOptionsBuilder methods

func (q *FindOneAndUpdateQuery[T]) Sort(sort bson.D) *FindOneAndUpdateQuery[T] {
	q.opts.SetSort(sort)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Project(projection bson.D) *FindOneAndUpdateQuery[T] {
	q.opts.SetProjection(projection)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Upsert(upsert bool) *FindOneAndUpdateQuery[T] {
	q.opts.SetUpsert(upsert)
	return q
}

func (q *FindOneAndUpdateQuery[T]) ReturnDocument(returnDocument options.ReturnDocument) *FindOneAndUpdateQuery[T] {
	q.opts.SetReturnDocument(returnDocument)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Collation(collation *options.Collation) *FindOneAndUpdateQuery[T] {
	q.opts.SetCollation(collation)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Hint(hint any) *FindOneAndUpdateQuery[T] {
	q.opts.SetHint(hint)
	return q
}

func (q *FindOneAndUpdateQuery[T]) Comment(comment string) *FindOneAndUpdateQuery[T] {
	q.opts.SetComment(comment)
	return q
}

func (q *FindOneAndUpdateQuery[T]) BypassDocumentValidation(bypass bool) *FindOneAndUpdateQuery[T] {
	q.opts.SetBypassDocumentValidation(bypass)
	return q
}

// Execute methods

func (q *FindOneAndUpdateQuery[T]) Exec(ctx context.Context) (*T, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventFindOneAndUpdate, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	var doc T
	err = q.coll.FindOneAndUpdate(ctx, q.filter.Build(), q.update.Build(), q.opts).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventFindOneAndUpdate, ctx, q, &doc)
		if err != nil {
			return nil, err
		}
	}

	return &doc, nil
}

func (q *FindOneAndUpdateQuery[T]) SingleResult(ctx context.Context) *mongo.SingleResult {
	return q.coll.FindOneAndUpdate(ctx, q.filter.Build(), q.update.Build(), q.opts)
}
