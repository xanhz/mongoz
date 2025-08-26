package queries

import (
	"context"

	"github.com/xanhz/mongoz/builders"
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DeleteOneQuery struct {
	basequery
	filter *builders.FilterBuilder
	opts   *options.DeleteOneOptionsBuilder
}

func DeleteOne(coll *mongo.Collection, hook *hooks.HookManager) *DeleteOneQuery {
	return &DeleteOneQuery{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		filter: builders.Filter(),
		opts:   options.DeleteOne(),
	}
}

func (q *DeleteOneQuery) GetFilter() any {
	return q.filter.Build()
}

// FilterBuilder methods

func (q *DeleteOneQuery) Where(condition bson.M) *DeleteOneQuery {
	q.filter.Where(condition)
	return q
}

func (q *DeleteOneQuery) And(conditions bson.A) *DeleteOneQuery {
	q.filter.And(conditions)
	return q
}

func (q *DeleteOneQuery) Or(conditions bson.A) *DeleteOneQuery {
	q.filter.Or(conditions)
	return q
}

func (q *DeleteOneQuery) Nor(conditions bson.A) *DeleteOneQuery {
	q.filter.Nor(conditions)
	return q
}

func (q *DeleteOneQuery) Equals(key string, value any) *DeleteOneQuery {
	q.filter.Equals(key, value)
	return q
}

func (q *DeleteOneQuery) Not(key string, value any) *DeleteOneQuery {
	q.filter.Not(key, value)
	return q
}

func (q *DeleteOneQuery) GreaterThan(key string, value any) *DeleteOneQuery {
	q.filter.GreaterThan(key, value)
	return q
}

func (q *DeleteOneQuery) GreaterThanOrEqual(key string, value any) *DeleteOneQuery {
	q.filter.GreaterThanOrEqual(key, value)
	return q
}

func (q *DeleteOneQuery) LessThan(key string, value any) *DeleteOneQuery {
	q.filter.LessThan(key, value)
	return q
}

func (q *DeleteOneQuery) LessThanOrEqual(key string, value any) *DeleteOneQuery {
	q.filter.LessThanOrEqual(key, value)
	return q
}

func (q *DeleteOneQuery) In(key string, value bson.A) *DeleteOneQuery {
	q.filter.In(key, value)
	return q
}

func (q *DeleteOneQuery) NotIn(key string, value bson.A) *DeleteOneQuery {
	q.filter.NotIn(key, value)
	return q
}

func (q *DeleteOneQuery) All(key string, value bson.A) *DeleteOneQuery {
	q.filter.All(key, value)
	return q
}

func (q *DeleteOneQuery) Exists(key string, value bool) *DeleteOneQuery {
	q.filter.Exists(key, value)
	return q
}

func (q *DeleteOneQuery) Regex(key string, regex bson.Regex) *DeleteOneQuery {
	q.filter.Regex(key, regex)
	return q
}

// DeleteOptionsBuilder methods

func (q *DeleteOneQuery) Collation(collation *options.Collation) *DeleteOneQuery {
	q.opts.SetCollation(collation)
	return q
}

func (q *DeleteOneQuery) Hint(hint any) *DeleteOneQuery {
	q.opts.SetHint(hint)
	return q
}

func (q *DeleteOneQuery) Comment(comment string) *DeleteOneQuery {
	q.opts.SetComment(comment)
	return q
}

// Execute methods

func (q *DeleteOneQuery) Exec(ctx context.Context) (*mongo.DeleteResult, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventDeleteOne, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	result, err := q.coll.DeleteOne(ctx, q.filter.Build(), q.opts)
	if err != nil {
		return nil, err
	}

	if q.hook != nil {
		_, err = q.hook.ExecPost(hooks.EventDeleteOne, ctx, q, result)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
