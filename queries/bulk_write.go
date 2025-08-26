package queries

import (
	"context"

	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type BulkWriteQuery struct {
	basequery
	writes []mongo.WriteModel
	opts   *options.BulkWriteOptionsBuilder
}

func BulkWrite(coll *mongo.Collection, hook *hooks.HookManager) *BulkWriteQuery {
	return &BulkWriteQuery{
		basequery: basequery{
			coll: coll,
			hook: hook,
		},
		writes: make([]mongo.WriteModel, 0),
		opts:   options.BulkWrite(),
	}
}

func (bw *BulkWriteQuery) GetWrites() []mongo.WriteModel {
	return bw.writes
}

func (bw *BulkWriteQuery) SetWrites(writes []mongo.WriteModel) *BulkWriteQuery {
	bw.writes = writes
	return bw
}

func (bw *BulkWriteQuery) Append(write mongo.WriteModel) *BulkWriteQuery {
	bw.writes = append(bw.writes, write)
	return bw
}

func (bw *BulkWriteQuery) DeleteOne(write *mongo.DeleteOneModel) *BulkWriteQuery {
	return bw.Append(write)
}

func (bw *BulkWriteQuery) DeleteMany(write *mongo.DeleteManyModel) *BulkWriteQuery {
	return bw.Append(write)
}

func (bw *BulkWriteQuery) InsertOne(write *mongo.InsertOneModel) *BulkWriteQuery {
	return bw.Append(write)
}

func (bw *BulkWriteQuery) UpdateOne(write *mongo.UpdateOneModel) *BulkWriteQuery {
	return bw.Append(write)
}

func (bw *BulkWriteQuery) UpdateMany(write *mongo.UpdateManyModel) *BulkWriteQuery {
	return bw.Append(write)
}

// BulkWriteOptionsBuilder methods

func (bw *BulkWriteQuery) Ordered(ordered bool) *BulkWriteQuery {
	bw.opts.SetOrdered(ordered)
	return bw
}

func (bw *BulkWriteQuery) BypassDocumentValidation(bypass bool) *BulkWriteQuery {
	bw.opts.SetBypassDocumentValidation(bypass)
	return bw
}

func (bw *BulkWriteQuery) Comment(comment string) *BulkWriteQuery {
	bw.opts.SetComment(comment)
	return bw
}

func (bw *BulkWriteQuery) Let(let any) *BulkWriteQuery {
	bw.opts.SetLet(let)
	return bw
}

// Execute methods

func (bw *BulkWriteQuery) Exec(ctx context.Context) (*mongo.BulkWriteResult, error) {
	var err error
	if bw.hook != nil {
		ctx, err = bw.hook.ExecPre(hooks.EventBulkWrite, ctx, bw)
		if err != nil {
			return nil, err
		}
	}

	result, err := bw.coll.BulkWrite(ctx, bw.writes, bw.opts)
	if err != nil {
		return nil, err
	}

	if bw.hook != nil {
		_, err = bw.hook.ExecPost(hooks.EventBulkWrite, ctx, bw, result)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
