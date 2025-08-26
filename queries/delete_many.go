package queries

import (
	"context"

	"github.com/xanhz/mongoz/builders"
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DeleteManyQuery struct {
	basequery
	filter *builders.FilterBuilder
	opts   *options.DeleteManyOptionsBuilder
}

func DeleteMany(coll *mongo.Collection, hook *hooks.HookManager) *DeleteManyQuery {
	return &DeleteManyQuery{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		opts:   options.DeleteMany(),
	}
}

func (q *DeleteManyQuery) GetFilter() any {
	return q.filter.Build()
}

// FilterBuilder methods

func (q *DeleteManyQuery) Where(condition bson.M) *DeleteManyQuery {
	q.filter.Where(condition)
	return q
}

func (q *DeleteManyQuery) And(conditions bson.A) *DeleteManyQuery {
	q.filter.And(conditions)
	return q
}

func (q *DeleteManyQuery) Or(conditions bson.A) *DeleteManyQuery {
	q.filter.Or(conditions)
	return q
}

func (q *DeleteManyQuery) Nor(conditions bson.A) *DeleteManyQuery {
	q.filter.Nor(conditions)
	return q
}

func (q *DeleteManyQuery) Equals(key string, value any) *DeleteManyQuery {
	q.filter.Equals(key, value)
	return q
}

func (q *DeleteManyQuery) Not(key string, value any) *DeleteManyQuery {
	q.filter.Not(key, value)
	return q
}

func (q *DeleteManyQuery) GreaterThan(key string, value any) *DeleteManyQuery {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *DeleteManyQuery) GreaterThanOrEqual(key string, value any) *DeleteManyQuery {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *DeleteManyQuery) LessThan(key string, value any) *DeleteManyQuery {
	q.filter.LessThan(key, value)
	return q
}

func (q *DeleteManyQuery) LessThanOrEqual(key string, value any) *DeleteManyQuery {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *DeleteManyQuery) In(key string, value bson.A) *DeleteManyQuery {
	q.filter.In(key, value)
	return q
}

func (q *DeleteManyQuery) NotIn(key string, value bson.A) *DeleteManyQuery {
	q.filter.NotIn(key, value)
	return q
}

func (q *DeleteManyQuery) All(key string, value bson.A) *DeleteManyQuery {
	q.filter.All(key, value)
	return q
}

func (q *DeleteManyQuery) Exists(key string, value bool) *DeleteManyQuery {
	q.filter.Exists(key, value)
	return q
}

func (q *DeleteManyQuery) Regex(key string, regex bson.Regex) *DeleteManyQuery {
	q.filter.Regex(key, regex)
	return q
}

// DeleteManyOptionsBuilder methods

func (q *DeleteManyQuery) Collation(collation *options.Collation) *DeleteManyQuery {
	q.opts.SetCollation(collation)
	return q
}

func (q *DeleteManyQuery) Hint(hint any) *DeleteManyQuery {
	q.opts.SetHint(hint)
	return q
}

func (q *DeleteManyQuery) Comment(comment string) *DeleteManyQuery {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *DeleteManyQuery) Exec(ctx context.Context) (*mongo.DeleteResult, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventDeleteMany, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	result, err := q.coll.DeleteMany(ctx, q.filter.Build(), q.opts)
	if err != nil {
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventDeleteMany, ctx, q, result)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
