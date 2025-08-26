package builders

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type FilterBuilder struct {
	filter bson.M
}

func Filter() *FilterBuilder {
	return &FilterBuilder{
		filter: bson.M{},
	}
}

func (builder *FilterBuilder) Where(condition bson.M) *FilterBuilder {
	for key, value := range condition {
		builder.filter[key] = value
	}
	return builder
}

func (builder *FilterBuilder) And(conditions bson.A) *FilterBuilder {
	builder.filter["$and"] = conditions
	return builder
}

func (builder *FilterBuilder) Or(conditions bson.A) *FilterBuilder {
	builder.filter["$or"] = conditions
	return builder
}

func (builder *FilterBuilder) Nor(conditions bson.A) *FilterBuilder {
	builder.filter["$nor"] = conditions
	return builder
}

func (builder *FilterBuilder) Equals(key string, value any) *FilterBuilder {
	builder.filter[key] = bson.M{"$eq": value}
	return builder
}

func (builder *FilterBuilder) Not(key string, value any) *FilterBuilder {
	builder.filter[key] = bson.M{"$ne": value}
	return builder
}

func (builder *FilterBuilder) GreaterThan(key string, value any) *FilterBuilder {
	builder.filter[key] = bson.M{"$gt": value}
	return builder
}

func (builder *FilterBuilder) GreaterThanOrEqual(key string, value any) *FilterBuilder {
	builder.filter[key] = bson.M{"$gte": value}
	return builder
}

func (builder *FilterBuilder) LessThan(key string, value any) *FilterBuilder {
	builder.filter[key] = bson.M{"$lt": value}
	return builder
}

func (builder *FilterBuilder) LessThanOrEqual(key string, value any) *FilterBuilder {
	builder.filter[key] = bson.M{"$lte": value}
	return builder
}

func (builder *FilterBuilder) In(key string, value bson.A) *FilterBuilder {
	builder.filter[key] = bson.M{"$in": value}
	return builder
}

func (builder *FilterBuilder) NotIn(key string, value bson.A) *FilterBuilder {
	builder.filter[key] = bson.M{"$nin": value}
	return builder
}

func (builder *FilterBuilder) All(key string, value bson.A) *FilterBuilder {
	builder.filter[key] = bson.M{"$all": value}
	return builder
}

func (builder *FilterBuilder) Exists(key string, value bool) *FilterBuilder {
	builder.filter[key] = bson.M{"$exists": value}
	return builder
}

func (builder *FilterBuilder) Regex(key string, regex bson.Regex) *FilterBuilder {
	builder.filter[key] = bson.M{"$regex": regex}
	return builder
}

func (builder *FilterBuilder) Build() any {
	return builder.filter
}
