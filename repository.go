package mongoz

import (
	"github.com/xanhz/mongoz/queries"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type IRepository[T any] interface {
	DBName() string
	CollectionName() string
	StartSession(opts ...options.Lister[options.SessionOptions]) (*mongo.Session, error)
	Aggregate() *queries.AggregateQuery
	BulkWrite() *queries.BulkWriteQuery
	Find() *queries.FindQuery[T]
	FindOne() *queries.FindOneQuery[T]
	FindOneAndUpdate() *queries.FindOneAndUpdateQuery[T]
	FindOneAndDelete() *queries.FindOneAndDeleteQuery[T]
	DeleteOne() *queries.DeleteOneQuery
	DeleteMany() *queries.DeleteManyQuery
	UpdateOne() *queries.UpdateOneQuery
	UpdateMany() *queries.UpdateManyQuery
	InsertOne() *queries.InsertOneQuery[T]
	InsertMany() *queries.InsertManyQuery[T]
}

type Config struct {
	Client         *mongo.Client
	DBName         string
	CollectionName string
}

type repository[T any] struct {
	client *mongo.Client
	coll   *mongo.Collection
}

func NewRepository[T any](conf Config) IRepository[T] {
	return &repository[T]{
		client: conf.Client,
		coll:   conf.Client.Database(conf.DBName).Collection(conf.CollectionName),
	}
}

func (r *repository[T]) DBName() string {
	return r.coll.Database().Name()
}

func (r *repository[T]) CollectionName() string {
	return r.coll.Name()
}

func (r *repository[T]) StartSession(opts ...options.Lister[options.SessionOptions]) (*mongo.Session, error) {
	return r.client.StartSession(opts...)
}

func (r *repository[T]) Aggregate() *queries.AggregateQuery {
	return queries.Aggregate(r.coll)
}

func (r *repository[T]) BulkWrite() *queries.BulkWriteQuery {
	return queries.BulkWrite(r.coll)
}

func (r *repository[T]) Find() *queries.FindQuery[T] {
	return queries.Find[T](r.coll)
}

func (r *repository[T]) FindOne() *queries.FindOneQuery[T] {
	return queries.FindOne[T](r.coll)
}

func (r *repository[T]) FindOneAndUpdate() *queries.FindOneAndUpdateQuery[T] {
	return queries.FindOneAndUpdate[T](r.coll)
}

func (r *repository[T]) FindOneAndDelete() *queries.FindOneAndDeleteQuery[T] {
	return queries.FindOneAndDelete[T](r.coll)
}

func (r *repository[T]) DeleteOne() *queries.DeleteOneQuery {
	return queries.DeleteOne(r.coll)
}

func (r *repository[T]) DeleteMany() *queries.DeleteManyQuery {
	return queries.DeleteMany(r.coll)
}

func (r *repository[T]) UpdateOne() *queries.UpdateOneQuery {
	return queries.UpdateOne(r.coll)
}

func (r *repository[T]) UpdateMany() *queries.UpdateManyQuery {
	return queries.UpdateMany(r.coll)
}

func (r *repository[T]) InsertOne() *queries.InsertOneQuery[T] {
	return queries.InsertOne[T](r.coll)
}

func (r *repository[T]) InsertMany() *queries.InsertManyQuery[T] {
	return queries.InsertMany[T](r.coll)
}
