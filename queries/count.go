package queries

import (
	"context"

	"github.com/xanhz/mongoz/builders"
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type CountQuery struct {
	basequery
	filter *builders.FilterBuilder
	opts   *options.CountOptionsBuilder
}

func Count(coll *mongo.Collection, hook *hooks.HookManager) *CountQuery {
	return &CountQuery{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		opts:   options.Count(),
	}
}

// FilterBuilder methods

func (q *CountQuery) Where(condition bson.M) *CountQuery {
	q.filter.Where(condition)
	return q
}

func (q *CountQuery) And(conditions bson.A) *CountQuery {
	q.filter.And(conditions)
	return q
}

func (q *CountQuery) Or(conditions bson.A) *CountQuery {
	q.filter.Or(conditions)
	return q
}

func (q *CountQuery) Nor(conditions bson.A) *CountQuery {
	q.filter.Nor(conditions)
	return q
}

func (q *CountQuery) Equals(key string, value any) *CountQuery {
	q.filter.Equals(key, value)
	return q
}

func (q *CountQuery) Not(key string, value any) *CountQuery {
	q.filter.Not(key, value)
	return q
}

func (q *CountQuery) GreaterThan(key string, value any) *CountQuery {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *CountQuery) GreaterThanOrEqual(key string, value any) *CountQuery {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *CountQuery) LessThan(key string, value any) *CountQuery {
	q.filter.LessThan(key, value)
	return q
}

func (q *CountQuery) LessThanOrEqual(key string, value any) *CountQuery {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *CountQuery) In(key string, value bson.A) *CountQuery {
	q.filter.In(key, value)
	return q
}

func (q *CountQuery) NotIn(key string, value bson.A) *CountQuery {
	q.filter.NotIn(key, value)
	return q
}

func (q *CountQuery) All(key string, value bson.A) *CountQuery {
	q.filter.All(key, value)
	return q
}

func (q *CountQuery) Exists(key string, value bool) *CountQuery {
	q.filter.Exists(key, value)
	return q
}

func (q *CountQuery) Regex(key string, regex bson.Regex) *CountQuery {
	q.filter.Regex(key, regex)
	return q
}

// CountOptionsBuilder methods

func (q *CountQuery) Hint(hint any) *CountQuery {
	q.opts.SetHint(hint)
	return q
}

func (q *CountQuery) Limit(limit int64) *CountQuery {
	q.opts.SetLimit(limit)
	return q
}

func (q *CountQuery) Skip(skip int64) *CountQuery {
	q.opts.SetSkip(skip)
	return q
}

func (q *CountQuery) Collation(collation *options.Collation) *CountQuery {
	q.opts.SetCollation(collation)
	return q
}

func (q *CountQuery) Comment(comment string) *CountQuery {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *CountQuery) Exec(ctx context.Context) (int64, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventCount, ctx, q)
		if err != nil {
			return 0, err
		}
	}

	result, err := q.coll.CountDocuments(ctx, q.filter.Build(), q.opts)
	if err != nil {
		return 0, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventCount, ctx, q, result)
		if err != nil {
			return 0, err
		}
	}

	return result, nil
}
