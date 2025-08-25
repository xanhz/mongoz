package mongoz

import (
	"context"
	"errors"
	"reflect"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type IRepository[T any] interface {
	DBName() string
	CollectionName() string
	StartSession(opts ...options.Lister[options.SessionOptions]) (*mongo.Session, error)
	Aggregate(ctx context.Context, pipeline any, opts ...options.Lister[options.AggregateOptions]) (any, error)
	BulkWrite(ctx context.Context, writes []mongo.WriteModel, opts ...options.Lister[options.BulkWriteOptions]) (*mongo.BulkWriteResult, error)
	Find(ctx context.Context, filter any, opts ...options.Lister[options.FindOptions]) ([]*T, error)
	FindByID(ctx context.Context, id any, opts ...options.Lister[options.FindOneOptions]) (*T, error)
	FindOne(ctx context.Context, filter any, opts ...options.Lister[options.FindOneOptions]) (*T, error)
	FindByIDAndUpdate(ctx context.Context, id any, update any, opts ...options.Lister[options.FindOneAndUpdateOptions]) (*T, error)
	FindOneAndUpdate(ctx context.Context, filter any, update any, opts ...options.Lister[options.FindOneAndUpdateOptions]) (*T, error)
	FindByIDAndDelete(ctx context.Context, id any, opts ...options.Lister[options.FindOneAndDeleteOptions]) (*T, error)
	FindOneAndDelete(ctx context.Context, filter any, opts ...options.Lister[options.FindOneAndDeleteOptions]) (*T, error)
	DeleteByID(ctx context.Context, id any, opts ...options.Lister[options.DeleteOneOptions]) (*mongo.DeleteResult, error)
	DeleteOne(ctx context.Context, filter any, opts ...options.Lister[options.DeleteOneOptions]) (*mongo.DeleteResult, error)
	DeleteMany(ctx context.Context, filter any, opts ...options.Lister[options.DeleteManyOptions]) (*mongo.DeleteResult, error)
	UpdateByID(ctx context.Context, id any, update any, opts ...options.Lister[options.UpdateOneOptions]) (*mongo.UpdateResult, error)
	UpdateOne(ctx context.Context, filter any, update any, opts ...options.Lister[options.UpdateOneOptions]) (*mongo.UpdateResult, error)
	UpdateMany(ctx context.Context, filter any, update any, opts ...options.Lister[options.UpdateManyOptions]) (*mongo.UpdateResult, error)
	InsertOne(ctx context.Context, doc *T, opts ...options.Lister[options.InsertOneOptions]) error
	InsertMany(ctx context.Context, docs []*T, opts ...options.Lister[options.InsertManyOptions]) error
}

type Config struct {
	Client         *mongo.Client
	DBName         string
	CollectionName string
}

type repository[T any] struct {
	client   *mongo.Client
	coll     *mongo.Collection
	dbName   string
	collName string
}

func New[T any](conf Config) IRepository[T] {
	return &repository[T]{
		client:   conf.Client,
		coll:     conf.Client.Database(conf.DBName).Collection(conf.CollectionName),
		dbName:   conf.DBName,
		collName: conf.CollectionName,
	}
}

func (r *repository[T]) DBName() string {
	return r.dbName
}

func (r *repository[T]) CollectionName() string {
	return r.collName
}

func (r *repository[T]) StartSession(opts ...options.Lister[options.SessionOptions]) (*mongo.Session, error) {
	return r.client.StartSession(opts...)
}

func (r *repository[T]) Aggregate(ctx context.Context, pipeline any, opts ...options.Lister[options.AggregateOptions]) (any, error) {
	cursor, err := r.coll.Aggregate(ctx, pipeline, opts...)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results any
	err = cursor.All(ctx, &results)
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (r *repository[T]) BulkWrite(ctx context.Context, writes []mongo.WriteModel, opts ...options.Lister[options.BulkWriteOptions]) (*mongo.BulkWriteResult, error) {
	result, err := r.coll.BulkWrite(ctx, writes, opts...)
	return result, err
}

func (r *repository[T]) DeleteByID(ctx context.Context, id any, opts ...options.Lister[options.DeleteOneOptions]) (*mongo.DeleteResult, error) {
	return r.DeleteOne(ctx, bson.M{"_id": id}, opts...)
}

func (r *repository[T]) DeleteMany(ctx context.Context, filter any, opts ...options.Lister[options.DeleteManyOptions]) (*mongo.DeleteResult, error) {
	result, err := r.coll.DeleteMany(ctx, filter, opts...)
	return result, err
}

func (r *repository[T]) DeleteOne(ctx context.Context, filter any, opts ...options.Lister[options.DeleteOneOptions]) (*mongo.DeleteResult, error) {
	result, err := r.coll.DeleteOne(ctx, filter, opts...)
	return result, err
}

func (r *repository[T]) Find(ctx context.Context, filter any, opts ...options.Lister[options.FindOptions]) ([]*T, error) {
	cursor, err := r.coll.Find(ctx, filter, opts...)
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
	return docs, nil
}

func (r *repository[T]) FindByID(ctx context.Context, id any, opts ...options.Lister[options.FindOneOptions]) (*T, error) {
	return r.FindOne(ctx, bson.M{"_id": id}, opts...)
}

func (r *repository[T]) FindByIDAndDelete(ctx context.Context, id any, opts ...options.Lister[options.FindOneAndDeleteOptions]) (*T, error) {
	return r.FindOneAndDelete(ctx, bson.M{"_id": id}, opts...)
}

func (r *repository[T]) FindByIDAndUpdate(ctx context.Context, id any, update any, opts ...options.Lister[options.FindOneAndUpdateOptions]) (*T, error) {
	return r.FindOneAndUpdate(ctx, bson.M{"_id": id}, update, opts...)
}

func (r *repository[T]) FindOne(ctx context.Context, filter any, opts ...options.Lister[options.FindOneOptions]) (*T, error) {
	result := r.coll.FindOne(ctx, filter, opts...)
	var doc T
	err := result.Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (r *repository[T]) FindOneAndDelete(ctx context.Context, filter any, opts ...options.Lister[options.FindOneAndDeleteOptions]) (*T, error) {
	result := r.coll.FindOneAndDelete(ctx, filter, opts...)
	var doc T
	err := result.Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (r *repository[T]) FindOneAndUpdate(ctx context.Context, filter any, update any, opts ...options.Lister[options.FindOneAndUpdateOptions]) (*T, error) {
	result := r.coll.FindOneAndUpdate(ctx, filter, update, opts...)
	var doc T
	err := result.Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (r *repository[T]) InsertMany(ctx context.Context, docs []*T, opts ...options.Lister[options.InsertManyOptions]) error {
	result, err := r.coll.InsertMany(ctx, docs, opts...)
	if err != nil {
		return err
	}

	for i, insertedID := range result.InsertedIDs {
		if insertedID == nil {
			continue
		}
		v := reflect.ValueOf(docs[i]).Elem()
		t := v.Type()

		for j := 0; j < t.NumField(); j++ {
			field := t.Field(j)
			if field.Name == "ID" || field.Tag.Get("bson") == "_id" || field.Tag.Get("bson") == "_id,omitempty" {
				f := v.Field(j)
				if f.CanSet() {
					idVal := reflect.ValueOf(insertedID)
					if idVal.Type().AssignableTo(f.Type()) {
						f.Set(idVal)
					}
				}
				break
			}
		}
	}

	return nil
}

func (r *repository[T]) InsertOne(ctx context.Context, doc *T, opts ...options.Lister[options.InsertOneOptions]) error {
	result, err := r.coll.InsertOne(ctx, doc, opts...)
	if err != nil {
		return err
	}

	if result.InsertedID != nil {
		v := reflect.ValueOf(doc).Elem()
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if field.Name == "ID" || field.Tag.Get("bson") == "_id" || field.Tag.Get("bson") == "_id,omitempty" {
				f := v.Field(i)
				if f.CanSet() {
					idVal := reflect.ValueOf(result.InsertedID)
					if idVal.Type().AssignableTo(f.Type()) {
						f.Set(idVal)
					}
				}
				break
			}
		}
	}

	return nil
}

func (r *repository[T]) UpdateByID(ctx context.Context, id any, update any, opts ...options.Lister[options.UpdateOneOptions]) (*mongo.UpdateResult, error) {
	return r.UpdateOne(ctx, bson.M{"_id": id}, update, opts...)
}

func (r *repository[T]) UpdateMany(ctx context.Context, filter any, update any, opts ...options.Lister[options.UpdateManyOptions]) (*mongo.UpdateResult, error) {
	result, err := r.coll.UpdateMany(ctx, filter, update, opts...)
	return result, err
}

func (r *repository[T]) UpdateOne(ctx context.Context, filter any, update any, opts ...options.Lister[options.UpdateOneOptions]) (*mongo.UpdateResult, error) {
	result, err := r.coll.UpdateOne(ctx, filter, update, opts...)
	return result, err
}
