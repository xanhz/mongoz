package queries

import (
	"context"

	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AggregateQuery struct {
	basequery
	pipeline []bson.D
	opts     *options.AggregateOptionsBuilder
}

func Aggregate(coll *mongo.Collection, hook *hooks.HookManager) *AggregateQuery {
	return &AggregateQuery{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		pipeline: make([]bson.D, 0),
		opts:     options.Aggregate(),
	}
}

func (q *AggregateQuery) GetPipeline() []bson.D {
	return q.pipeline
}

func (q *AggregateQuery) SetPipeline(pipeline []bson.D) *AggregateQuery {
	q.pipeline = pipeline
	return q
}

// Pipeline stage methods

func (q *AggregateQuery) Match(filter bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$match", Value: filter}})
	return q
}

func (q *AggregateQuery) Project(projection bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$project", Value: projection}})
	return q
}

func (q *AggregateQuery) Group(group bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$group", Value: group}})
	return q
}

func (q *AggregateQuery) Sort(sort bson.D) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$sort", Value: sort}})
	return q
}

func (q *AggregateQuery) Limit(limit int64) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$limit", Value: limit}})
	return q
}

func (q *AggregateQuery) Skip(skip int64) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$skip", Value: skip}})
	return q
}

func (q *AggregateQuery) Unwind(path string) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$unwind", Value: path}})
	return q
}

func (q *AggregateQuery) UnwindWithOptions(options bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$unwind", Value: options}})
	return q
}

func (q *AggregateQuery) Lookup(lookup bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$lookup", Value: lookup}})
	return q
}

func (q *AggregateQuery) AddFields(fields bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$addFields", Value: fields}})
	return q
}

func (q *AggregateQuery) Set(fields bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$set", Value: fields}})
	return q
}

func (q *AggregateQuery) Unset(fields ...string) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$unset", Value: fields}})
	return q
}

func (q *AggregateQuery) ReplaceRoot(newRoot bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$replaceRoot", Value: newRoot}})
	return q
}

func (q *AggregateQuery) ReplaceWith(expression any) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$replaceWith", Value: expression}})
	return q
}

func (q *AggregateQuery) Sample(size int32) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$sample", Value: bson.M{"size": size}}})
	return q
}

func (q *AggregateQuery) Count(field string) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$count", Value: field}})
	return q
}

func (q *AggregateQuery) Facet(facets bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$facet", Value: facets}})
	return q
}

func (q *AggregateQuery) Bucket(bucket bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$bucket", Value: bucket}})
	return q
}

func (q *AggregateQuery) BucketAuto(bucketAuto bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$bucketAuto", Value: bucketAuto}})
	return q
}

func (q *AggregateQuery) SortByCount(expression any) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$sortByCount", Value: expression}})
	return q
}

func (q *AggregateQuery) GeoNear(geoNear bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$geoNear", Value: geoNear}})
	return q
}

func (q *AggregateQuery) GraphLookup(graphLookup bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$graphLookup", Value: graphLookup}})
	return q
}

func (q *AggregateQuery) Redact(expression any) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$redact", Value: expression}})
	return q
}

func (q *AggregateQuery) Out(collection string) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$out", Value: collection}})
	return q
}

func (q *AggregateQuery) Merge(merge bson.M) *AggregateQuery {
	q.pipeline = append(q.pipeline, bson.D{bson.E{Key: "$merge", Value: merge}})
	return q
}

// AggregateOptionsBuilder methods

func (q *AggregateQuery) AllowDiskUse(allow bool) *AggregateQuery {
	q.opts.SetAllowDiskUse(allow)
	return q
}

func (q *AggregateQuery) BatchSize(batchSize int32) *AggregateQuery {
	q.opts.SetBatchSize(batchSize)
	return q
}

func (q *AggregateQuery) BypassDocumentValidation(bypass bool) *AggregateQuery {
	q.opts.SetBypassDocumentValidation(bypass)
	return q
}

func (q *AggregateQuery) Collation(collation *options.Collation) *AggregateQuery {
	q.opts.SetCollation(collation)
	return q
}

func (q *AggregateQuery) Comment(comment string) *AggregateQuery {
	q.opts.SetComment(comment)
	return q
}

func (q *AggregateQuery) Hint(hint any) *AggregateQuery {
	q.opts.SetHint(hint)
	return q
}

func (q *AggregateQuery) Let(let any) *AggregateQuery {
	q.opts.SetLet(let)
	return q
}

// Execute methods

func (q *AggregateQuery) Exec(ctx context.Context) ([]any, error) {
	var err error
	if q.hook != nil {
		ctx, err = q.hook.ExecPre(hooks.EventAggregate, ctx, q)
		if err != nil {
			return nil, err
		}
	}

	cursor, err := q.coll.Aggregate(ctx, q.pipeline, q.opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	docs := make([]any, 0)
	for cursor.Next(ctx) {
		var doc any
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
		_, err = q.hook.ExecPost(hooks.EventAggregate, ctx, q, docs)
		if err != nil {
			return nil, err
		}
	}

	return docs, nil
}

func (q *AggregateQuery) Cursor(ctx context.Context) (*mongo.Cursor, error) {
	return q.coll.Aggregate(ctx, q.pipeline, q.opts)
}
