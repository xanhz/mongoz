package builders

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type UpdateBuilder struct {
	update bson.M
}

func Update() *UpdateBuilder {
	return &UpdateBuilder{
		update: bson.M{},
	}
}

// Set operations
func (builder *UpdateBuilder) Set(field string, value any) *UpdateBuilder {
	if builder.update["$set"] == nil {
		builder.update["$set"] = bson.M{}
	}
	builder.update["$set"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) SetFields(fields bson.M) *UpdateBuilder {
	if builder.update["$set"] == nil {
		builder.update["$set"] = bson.M{}
	}
	for key, value := range fields {
		builder.update["$set"].(bson.M)[key] = value
	}
	return builder
}

// Unset operations
func (builder *UpdateBuilder) Unset(field string) *UpdateBuilder {
	if builder.update["$unset"] == nil {
		builder.update["$unset"] = bson.M{}
	}
	builder.update["$unset"].(bson.M)[field] = ""
	return builder
}

func (builder *UpdateBuilder) UnsetFields(fields ...string) *UpdateBuilder {
	if builder.update["$unset"] == nil {
		builder.update["$unset"] = bson.M{}
	}
	for _, field := range fields {
		builder.update["$unset"].(bson.M)[field] = ""
	}
	return builder
}

// Increment operations
func (builder *UpdateBuilder) Inc(field string, value any) *UpdateBuilder {
	if builder.update["$inc"] == nil {
		builder.update["$inc"] = bson.M{}
	}
	builder.update["$inc"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) IncFields(fields bson.M) *UpdateBuilder {
	if builder.update["$inc"] == nil {
		builder.update["$inc"] = bson.M{}
	}
	for key, value := range fields {
		builder.update["$inc"].(bson.M)[key] = value
	}
	return builder
}

// Multiply operations
func (builder *UpdateBuilder) Mul(field string, value any) *UpdateBuilder {
	if builder.update["$mul"] == nil {
		builder.update["$mul"] = bson.M{}
	}
	builder.update["$mul"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) MulFields(fields bson.M) *UpdateBuilder {
	if builder.update["$mul"] == nil {
		builder.update["$mul"] = bson.M{}
	}
	for key, value := range fields {
		builder.update["$mul"].(bson.M)[key] = value
	}
	return builder
}

// Min operations
func (builder *UpdateBuilder) Min(field string, value any) *UpdateBuilder {
	if builder.update["$min"] == nil {
		builder.update["$min"] = bson.M{}
	}
	builder.update["$min"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) MinFields(fields bson.M) *UpdateBuilder {
	if builder.update["$min"] == nil {
		builder.update["$min"] = bson.M{}
	}
	for key, value := range fields {
		builder.update["$min"].(bson.M)[key] = value
	}
	return builder
}

// Max operations
func (builder *UpdateBuilder) Max(field string, value any) *UpdateBuilder {
	if builder.update["$max"] == nil {
		builder.update["$max"] = bson.M{}
	}
	builder.update["$max"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) MaxFields(fields bson.M) *UpdateBuilder {
	if builder.update["$max"] == nil {
		builder.update["$max"] = bson.M{}
	}
	for key, value := range fields {
		builder.update["$max"].(bson.M)[key] = value
	}
	return builder
}

// CurrentDate operations
func (builder *UpdateBuilder) CurrentDate(field string) *UpdateBuilder {
	if builder.update["$currentDate"] == nil {
		builder.update["$currentDate"] = bson.M{}
	}
	builder.update["$currentDate"].(bson.M)[field] = true
	return builder
}

func (builder *UpdateBuilder) CurrentDateFields(fields ...string) *UpdateBuilder {
	if builder.update["$currentDate"] == nil {
		builder.update["$currentDate"] = bson.M{}
	}
	for _, field := range fields {
		builder.update["$currentDate"].(bson.M)[field] = true
	}
	return builder
}

// Array operations
func (builder *UpdateBuilder) Push(field string, value any) *UpdateBuilder {
	if builder.update["$push"] == nil {
		builder.update["$push"] = bson.M{}
	}
	builder.update["$push"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) Pull(field string, value any) *UpdateBuilder {
	if builder.update["$pull"] == nil {
		builder.update["$pull"] = bson.M{}
	}
	builder.update["$pull"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) AddToSet(field string, value any) *UpdateBuilder {
	if builder.update["$addToSet"] == nil {
		builder.update["$addToSet"] = bson.M{}
	}
	builder.update["$addToSet"].(bson.M)[field] = value
	return builder
}

func (builder *UpdateBuilder) PopFirst(field string) *UpdateBuilder {
	if builder.update["$pop"] == nil {
		builder.update["$pop"] = bson.M{}
	}
	builder.update["$pop"].(bson.M)[field] = -1
	return builder
}

func (builder *UpdateBuilder) PopLast(field string) *UpdateBuilder {
	if builder.update["$pop"] == nil {
		builder.update["$pop"] = bson.M{}
	}
	builder.update["$pop"].(bson.M)[field] = 1
	return builder
}

// Generic update document
func (builder *UpdateBuilder) UpdateDoc(update bson.M) *UpdateBuilder {
	builder.update = update
	return builder
}

// Build the final update document
func (builder *UpdateBuilder) Build() any {
	return builder.update
}
