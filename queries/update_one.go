package queries

import (
	"context"

	"github.com/xanhz/mongoz/builders"
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UpdateOneQuery struct {
	basequery
	filter *builders.FilterBuilder
	update *builders.UpdateBuilder
	opts   *options.UpdateOneOptionsBuilder
}

func UpdateOne(coll *mongo.Collection, hook *hooks.HookManager) *UpdateOneQuery {
	return &UpdateOneQuery{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		update: builders.Update(),
		opts:   options.UpdateOne(),
	}
}

func (q *UpdateOneQuery) GetFilter() any {
	return q.filter.Build()
}

func (q *UpdateOneQuery) GetUpdate() any {
	return q.update.Build()
}

// FilterBuilder methods

func (q *UpdateOneQuery) Where(condition bson.M) *UpdateOneQuery {
	q.filter.Where(condition)
	return q
}

func (q *UpdateOneQuery) And(conditions bson.A) *UpdateOneQuery {
	q.filter.And(conditions)
	return q
}

func (q *UpdateOneQuery) Or(conditions bson.A) *UpdateOneQuery {
	q.filter.Or(conditions)
	return q
}

func (q *UpdateOneQuery) Nor(conditions bson.A) *UpdateOneQuery {
	q.filter.Nor(conditions)
	return q
}

func (q *UpdateOneQuery) Equals(key string, value any) *UpdateOneQuery {
	q.filter.Equals(key, value)
	return q
}

func (q *UpdateOneQuery) Not(key string, value any) *UpdateOneQuery {
	q.filter.Not(key, value)
	return q
}

func (q *UpdateOneQuery) GreaterThan(key string, value any) *UpdateOneQuery {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *UpdateOneQuery) GreaterThanOrEqual(key string, value any) *UpdateOneQuery {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *UpdateOneQuery) LessThan(key string, value any) *UpdateOneQuery {
	q.filter.LessThan(key, value)
	return q
}

func (q *UpdateOneQuery) LessThanOrEqual(key string, value any) *UpdateOneQuery {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *UpdateOneQuery) In(key string, value bson.A) *UpdateOneQuery {
	q.filter.In(key, value)
	return q
}

func (q *UpdateOneQuery) NotIn(key string, value bson.A) *UpdateOneQuery {
	q.filter.NotIn(key, value)
	return q
}

func (q *UpdateOneQuery) All(key string, value bson.A) *UpdateOneQuery {
	q.filter.All(key, value)
	return q
}

func (q *UpdateOneQuery) Exists(key string, value bool) *UpdateOneQuery {
	q.filter.Exists(key, value)
	return q
}

func (q *UpdateOneQuery) Regex(key string, regex bson.Regex) *UpdateOneQuery {
	q.filter.Regex(key, regex)
	return q
}

// Update operations

func (q *UpdateOneQuery) Set(field string, value any) *UpdateOneQuery {
	q.update.Set(field, value)
	return q
}

func (q *UpdateOneQuery) SetFields(update bson.M) *UpdateOneQuery {
	q.update.SetFields(update)
	return q
}

func (q *UpdateOneQuery) Unset(fields ...string) *UpdateOneQuery {
	q.update.UnsetFields(fields...)
	return q
}

func (q *UpdateOneQuery) Inc(field string, value any) *UpdateOneQuery {
	q.update.Inc(field, value)
	return q
}

func (q *UpdateOneQuery) IncFields(update bson.M) *UpdateOneQuery {
	q.update.IncFields(update)
	return q
}

func (q *UpdateOneQuery) Mul(field string, value any) *UpdateOneQuery {
	q.update.Mul(field, value)
	return q
}

func (q *UpdateOneQuery) MulFields(update bson.M) *UpdateOneQuery {
	q.update.MulFields(update)
	return q
}

func (q *UpdateOneQuery) Min(field string, value any) *UpdateOneQuery {
	q.update.Min(field, value)
	return q
}

func (q *UpdateOneQuery) MinFields(update bson.M) *UpdateOneQuery {
	q.update.MinFields(update)
	return q
}

func (q *UpdateOneQuery) Max(field string, value any) *UpdateOneQuery {
	q.update.Max(field, value)
	return q
}

func (q *UpdateOneQuery) MaxFields(update bson.M) *UpdateOneQuery {
	q.update.MaxFields(update)
	return q
}

func (q *UpdateOneQuery) CurrentDate(fields ...string) *UpdateOneQuery {
	q.update.CurrentDateFields(fields...)
	return q
}

func (q *UpdateOneQuery) Push(field string, value any) *UpdateOneQuery {
	q.update.Push(field, value)
	return q
}

func (q *UpdateOneQuery) Pull(field string, value any) *UpdateOneQuery {
	q.update.Pull(field, value)
	return q
}

func (q *UpdateOneQuery) AddToSet(field string, value any) *UpdateOneQuery {
	q.update.AddToSet(field, value)
	return q
}

func (q *UpdateOneQuery) PopFirst(field string) *UpdateOneQuery {
	q.update.PopFirst(field)
	return q
}

func (q *UpdateOneQuery) PopLast(field string) *UpdateOneQuery {
	q.update.PopLast(field)
	return q
}

func (q *UpdateOneQuery) UpdateDoc(update bson.M) *UpdateOneQuery {
	q.update.UpdateDoc(update)
	return q
}

// UpdateOneOptionsBuilder methods

func (q *UpdateOneQuery) Upsert(upsert bool) *UpdateOneQuery {
	q.opts.SetUpsert(upsert)
	return q
}

func (q *UpdateOneQuery) ArrayFilters(filters []any) *UpdateOneQuery {
	q.opts.SetArrayFilters(filters)
	return q
}

func (q *UpdateOneQuery) Collation(collation *options.Collation) *UpdateOneQuery {
	q.opts.SetCollation(collation)
	return q
}

func (q *UpdateOneQuery) Hint(hint any) *UpdateOneQuery {
	q.opts.SetHint(hint)
	return q
}

func (q *UpdateOneQuery) Comment(comment string) *UpdateOneQuery {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *UpdateOneQuery) Exec(ctx context.Context) (*mongo.UpdateResult, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventUpdateOne, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	result, err := q.coll.UpdateOne(ctx, q.filter.Build(), q.update.Build(), q.opts)
	if err != nil {
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventUpdateOne, ctx, q, result)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
