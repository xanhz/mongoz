package queries

import (
	"context"

	"github.com/xanhz/mongoz/builders"
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UpdateManyQuery struct {
	basequery
	filter *builders.FilterBuilder
	update *builders.UpdateBuilder
	opts   *options.UpdateManyOptionsBuilder
}

func UpdateMany(coll *mongo.Collection, hook *hooks.HookManager) *UpdateManyQuery {
	return &UpdateManyQuery{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		update: builders.Update(),
		opts:   options.UpdateMany(),
	}
}

func (q *UpdateManyQuery) GetFilter() any {
	return q.filter.Build()
}

func (q *UpdateManyQuery) GetUpdate() any {
	return q.update.Build()
}

// FilterBuilder methods

func (q *UpdateManyQuery) Where(condition bson.M) *UpdateManyQuery {
	q.filter.Where(condition)
	return q
}

func (q *UpdateManyQuery) And(conditions bson.A) *UpdateManyQuery {
	q.filter.And(conditions)
	return q
}

func (q *UpdateManyQuery) Or(conditions bson.A) *UpdateManyQuery {
	q.filter.Or(conditions)
	return q
}

func (q *UpdateManyQuery) Nor(conditions bson.A) *UpdateManyQuery {
	q.filter.Nor(conditions)
	return q
}

func (q *UpdateManyQuery) Equals(key string, value any) *UpdateManyQuery {
	q.filter.Equals(key, value)
	return q
}

func (q *UpdateManyQuery) Not(key string, value any) *UpdateManyQuery {
	q.filter.Not(key, value)
	return q
}

func (q *UpdateManyQuery) GreaterThan(key string, value any) *UpdateManyQuery {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *UpdateManyQuery) GreaterThanOrEqual(key string, value any) *UpdateManyQuery {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *UpdateManyQuery) LessThan(key string, value any) *UpdateManyQuery {
	q.filter.LessThan(key, value)
	return q
}

func (q *UpdateManyQuery) LessThanOrEqual(key string, value any) *UpdateManyQuery {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *UpdateManyQuery) In(key string, value bson.A) *UpdateManyQuery {
	q.filter.In(key, value)
	return q
}

func (q *UpdateManyQuery) NotIn(key string, value bson.A) *UpdateManyQuery {
	q.filter.NotIn(key, value)
	return q
}

func (q *UpdateManyQuery) All(key string, value bson.A) *UpdateManyQuery {
	q.filter.All(key, value)
	return q
}

func (q *UpdateManyQuery) Exists(key string, value bool) *UpdateManyQuery {
	q.filter.Exists(key, value)
	return q
}

func (q *UpdateManyQuery) Regex(key string, regex bson.Regex) *UpdateManyQuery {
	q.filter.Regex(key, regex)
	return q
}

// Update operations

func (q *UpdateManyQuery) Set(field string, value any) *UpdateManyQuery {
	q.update.Set(field, value)
	return q
}

func (q *UpdateManyQuery) SetFields(update bson.M) *UpdateManyQuery {
	q.update.SetFields(update)
	return q
}

func (q *UpdateManyQuery) Unset(fields ...string) *UpdateManyQuery {
	q.update.UnsetFields(fields...)
	return q
}

func (q *UpdateManyQuery) Inc(field string, value any) *UpdateManyQuery {
	q.update.Inc(field, value)
	return q
}

func (q *UpdateManyQuery) IncFields(update bson.M) *UpdateManyQuery {
	q.update.IncFields(update)
	return q
}

func (q *UpdateManyQuery) Mul(field string, value any) *UpdateManyQuery {
	q.update.Mul(field, value)
	return q
}

func (q *UpdateManyQuery) MulFields(update bson.M) *UpdateManyQuery {
	q.update.MulFields(update)
	return q
}

func (q *UpdateManyQuery) Min(field string, value any) *UpdateManyQuery {
	q.update.Min(field, value)
	return q
}

func (q *UpdateManyQuery) MinFields(update bson.M) *UpdateManyQuery {
	q.update.MinFields(update)
	return q
}

func (q *UpdateManyQuery) Max(field string, value any) *UpdateManyQuery {
	q.update.Max(field, value)
	return q
}

func (q *UpdateManyQuery) MaxFields(update bson.M) *UpdateManyQuery {
	q.update.MaxFields(update)
	return q
}

func (q *UpdateManyQuery) CurrentDate(fields ...string) *UpdateManyQuery {
	q.update.CurrentDateFields(fields...)
	return q
}

func (q *UpdateManyQuery) Push(field string, value any) *UpdateManyQuery {
	q.update.Push(field, value)
	return q
}

func (q *UpdateManyQuery) Pull(field string, value any) *UpdateManyQuery {
	q.update.Pull(field, value)
	return q
}

func (q *UpdateManyQuery) AddToSet(field string, value any) *UpdateManyQuery {
	q.update.AddToSet(field, value)
	return q
}

func (q *UpdateManyQuery) PopFirst(field string) *UpdateManyQuery {
	q.update.PopFirst(field)
	return q
}

func (q *UpdateManyQuery) PopLast(field string) *UpdateManyQuery {
	q.update.PopLast(field)
	return q
}

func (q *UpdateManyQuery) UpdateDoc(update bson.M) *UpdateManyQuery {
	q.update.UpdateDoc(update)
	return q
}

// UpdateManyOptionsBuilder methods

func (q *UpdateManyQuery) Upsert(upsert bool) *UpdateManyQuery {
	q.opts.SetUpsert(upsert)
	return q
}

func (q *UpdateManyQuery) ArrayFilters(filters []any) *UpdateManyQuery {
	q.opts.SetArrayFilters(filters)
	return q
}

func (q *UpdateManyQuery) Collation(collation *options.Collation) *UpdateManyQuery {
	q.opts.SetCollation(collation)
	return q
}

func (q *UpdateManyQuery) Hint(hint any) *UpdateManyQuery {
	q.opts.SetHint(hint)
	return q
}

func (q *UpdateManyQuery) Comment(comment string) *UpdateManyQuery {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *UpdateManyQuery) Exec(ctx context.Context) (*mongo.UpdateResult, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventUpdateMany, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	result, err := q.coll.UpdateMany(ctx, q.filter.Build(), q.update.Build(), q.opts)
	if err != nil {
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventUpdateMany, ctx, q, result)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
