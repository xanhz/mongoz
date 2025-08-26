package queries

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type BulkWriteQuery struct {
	coll   *mongo.Collection
	writes []mongo.WriteModel
	opts   *options.BulkWriteOptionsBuilder
}

func BulkWrite(coll *mongo.Collection) *BulkWriteQuery {
	return &BulkWriteQuery{coll: coll, writes: make([]mongo.WriteModel, 0), opts: options.BulkWrite()}
}

func (bw *BulkWriteQuery) append(write mongo.WriteModel) *BulkWriteQuery {
	bw.writes = append(bw.writes, write)
	return bw
}

func (bw *BulkWriteQuery) DeleteOne(write *mongo.DeleteOneModel) *BulkWriteQuery {
	return bw.append(write)
}

func (bw *BulkWriteQuery) DeleteMany(write *mongo.DeleteManyModel) *BulkWriteQuery {
	return bw.append(write)
}

func (bw *BulkWriteQuery) InsertOne(write *mongo.InsertOneModel) *BulkWriteQuery {
	return bw.append(write)
}

func (bw *BulkWriteQuery) UpdateOne(write *mongo.UpdateOneModel) *BulkWriteQuery {
	return bw.append(write)
}

func (bw *BulkWriteQuery) UpdateMany(write *mongo.UpdateManyModel) *BulkWriteQuery {
	return bw.append(write)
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
	return bw.coll.BulkWrite(ctx, bw.writes, bw.opts)
}
