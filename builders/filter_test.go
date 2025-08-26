package builders

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestFilter(t *testing.T) {
	builder := Filter()

	if builder == nil {
		t.Error("Filter() should return a non-nil FilterBuilder")
		return
	}

	if builder.filter == nil {
		t.Error("FilterBuilder should have initialized filter map")
		return
	}

	if len(builder.filter) != 0 {
		t.Error("FilterBuilder should start with empty filter map")
	}
}

func TestFilterBuilder_Where(t *testing.T) {
	tests := []struct {
		name      string
		condition bson.M
		expected  bson.M
	}{
		{
			name:      "single condition",
			condition: bson.M{"name": "John"},
			expected:  bson.M{"name": "John"},
		},
		{
			name:      "multiple conditions",
			condition: bson.M{"name": "John", "age": 30},
			expected:  bson.M{"name": "John", "age": 30},
		},
		{
			name:      "nested condition",
			condition: bson.M{"address.city": "New York"},
			expected:  bson.M{"address.city": "New York"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := Filter().Where(tt.condition)
			result := builder.Build().(bson.M)

			for key, value := range tt.expected {
				if result[key] != value {
					t.Errorf("Expected %v for key %s, got %v", value, key, result[key])
				}
			}
		})
	}
}

func TestFilterBuilder_Chaining(t *testing.T) {
	builder := Filter().Where(bson.M{"name": "John"}).Where(bson.M{"age": 30})
	result := builder.Build().(bson.M)

	if result["name"] != "John" {
		t.Errorf("Expected name to be 'John', got %v", result["name"])
	}

	if result["age"] != 30 {
		t.Errorf("Expected age to be 30, got %v", result["age"])
	}
}

func TestFilterBuilder_And(t *testing.T) {
	conditions := bson.A{
		bson.M{"name": "John"},
		bson.M{"age": bson.M{"$gt": 18}},
	}

	builder := Filter().And(conditions)
	result := builder.Build().(bson.M)

	andConditions, exists := result["$and"]
	if !exists {
		t.Error("Expected $and field to exist")
	}

	if len(andConditions.(bson.A)) != 2 {
		t.Errorf("Expected 2 conditions in $and, got %d", len(andConditions.(bson.A)))
	}
}

func TestFilterBuilder_Or(t *testing.T) {
	conditions := bson.A{
		bson.M{"name": "John"},
		bson.M{"name": "Jane"},
	}

	builder := Filter().Or(conditions)
	result := builder.Build().(bson.M)

	orConditions, exists := result["$or"]
	if !exists {
		t.Error("Expected $or field to exist")
	}

	if len(orConditions.(bson.A)) != 2 {
		t.Errorf("Expected 2 conditions in $or, got %d", len(orConditions.(bson.A)))
	}
}

func TestFilterBuilder_Nor(t *testing.T) {
	conditions := bson.A{
		bson.M{"name": "John"},
		bson.M{"age": bson.M{"$lt": 18}},
	}

	builder := Filter().Nor(conditions)
	result := builder.Build().(bson.M)

	norConditions, exists := result["$nor"]
	if !exists {
		t.Error("Expected $nor field to exist")
	}

	if len(norConditions.(bson.A)) != 2 {
		t.Errorf("Expected 2 conditions in $nor, got %d", len(norConditions.(bson.A)))
	}
}

func TestFilterBuilder_Equals(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		value    interface{}
		expected bson.M
	}{
		{
			name:     "string value",
			key:      "name",
			value:    "John",
			expected: bson.M{"$eq": "John"},
		},
		{
			name:     "integer value",
			key:      "age",
			value:    30,
			expected: bson.M{"$eq": 30},
		},
		{
			name:     "boolean value",
			key:      "active",
			value:    true,
			expected: bson.M{"$eq": true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := Filter().Equals(tt.key, tt.value)
			result := builder.Build().(bson.M)

			fieldValue, exists := result[tt.key]
			if !exists {
				t.Errorf("Expected field %s to exist", tt.key)
			}

			fieldMap := fieldValue.(bson.M)
			if fieldMap["$eq"] != tt.value {
				t.Errorf("Expected %v, got %v", tt.value, fieldMap["$eq"])
			}
		})
	}
}

func TestFilterBuilder_Not(t *testing.T) {
	builder := Filter().Not("name", "John")
	result := builder.Build().(bson.M)

	nameField := result["name"].(bson.M)
	if nameField["$ne"] != "John" {
		t.Errorf("Expected $ne to be 'John', got %v", nameField["$ne"])
	}
}

func TestFilterBuilder_GreaterThan(t *testing.T) {
	builder := Filter().GreaterThan("age", 18)
	result := builder.Build().(bson.M)

	ageField := result["age"].(bson.M)
	if ageField["$gt"] != 18 {
		t.Errorf("Expected $gt to be 18, got %v", ageField["$gt"])
	}
}

func TestFilterBuilder_GreaterThanOrEqual(t *testing.T) {
	builder := Filter().GreaterThanOrEqual("age", 18)
	result := builder.Build().(bson.M)

	ageField := result["age"].(bson.M)
	if ageField["$gte"] != 18 {
		t.Errorf("Expected $gte to be 18, got %v", ageField["$gte"])
	}
}

func TestFilterBuilder_LessThan(t *testing.T) {
	builder := Filter().LessThan("age", 65)
	result := builder.Build().(bson.M)

	ageField := result["age"].(bson.M)
	if ageField["$lt"] != 65 {
		t.Errorf("Expected $lt to be 65, got %v", ageField["$lt"])
	}
}

func TestFilterBuilder_LessThanOrEqual(t *testing.T) {
	builder := Filter().LessThanOrEqual("age", 65)
	result := builder.Build().(bson.M)

	ageField := result["age"].(bson.M)
	if ageField["$lte"] != 65 {
		t.Errorf("Expected $lte to be 65, got %v", ageField["$lte"])
	}
}

func TestFilterBuilder_In(t *testing.T) {
	values := bson.A{"John", "Jane", "Bob"}
	builder := Filter().In("name", values)
	result := builder.Build().(bson.M)

	nameField := result["name"].(bson.M)
	inValues := nameField["$in"].(bson.A)

	if len(inValues) != 3 {
		t.Errorf("Expected 3 values in $in, got %d", len(inValues))
	}

	for i, expected := range values {
		if inValues[i] != expected {
			t.Errorf("Expected %v at index %d, got %v", expected, i, inValues[i])
		}
	}
}

func TestFilterBuilder_NotIn(t *testing.T) {
	values := bson.A{"admin", "moderator"}
	builder := Filter().NotIn("role", values)
	result := builder.Build().(bson.M)

	roleField := result["role"].(bson.M)
	ninValues := roleField["$nin"].(bson.A)

	if len(ninValues) != 2 {
		t.Errorf("Expected 2 values in $nin, got %d", len(ninValues))
	}
}

func TestFilterBuilder_All(t *testing.T) {
	values := bson.A{"tag1", "tag2"}
	builder := Filter().All("tags", values)
	result := builder.Build().(bson.M)

	tagsField := result["tags"].(bson.M)
	allValues := tagsField["$all"].(bson.A)

	if len(allValues) != 2 {
		t.Errorf("Expected 2 values in $all, got %d", len(allValues))
	}
}

func TestFilterBuilder_Exists(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		value    bool
		expected bool
	}{
		{
			name:     "field exists",
			key:      "email",
			value:    true,
			expected: true,
		},
		{
			name:     "field does not exist",
			key:      "phone",
			value:    false,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := Filter().Exists(tt.key, tt.value)
			result := builder.Build().(bson.M)

			fieldValue := result[tt.key].(bson.M)
			if fieldValue["$exists"] != tt.expected {
				t.Errorf("Expected $exists to be %v, got %v", tt.expected, fieldValue["$exists"])
			}
		})
	}
}

func TestFilterBuilder_Regex(t *testing.T) {
	regex := bson.Regex{Pattern: "^John", Options: "i"}
	builder := Filter().Regex("name", regex)
	result := builder.Build().(bson.M)

	nameField := result["name"].(bson.M)
	regexValue := nameField["$regex"].(bson.Regex)

	if regexValue.Pattern != "^John" {
		t.Errorf("Expected regex pattern to be '^John', got %s", regexValue.Pattern)
	}

	if regexValue.Options != "i" {
		t.Errorf("Expected regex options to be 'i', got %s", regexValue.Options)
	}
}

func TestFilterBuilder_ComplexQuery(t *testing.T) {
	// Test a complex query combining multiple filters
	builder := Filter().
		Where(bson.M{"status": "active"}).
		GreaterThan("age", 18).
		LessThan("age", 65).
		In("department", bson.A{"engineering", "sales"}).
		Exists("email", true)

	result := builder.Build().(bson.M)

	// Check status
	if result["status"] != "active" {
		t.Errorf("Expected status to be 'active', got %v", result["status"])
	}

	// Check age greater than
	ageField := result["age"].(bson.M)
	if ageField["$lt"] != 65 {
		t.Errorf("Expected age $lt to be 65, got %v", ageField["$lt"])
	}

	// Check department in
	deptField := result["department"].(bson.M)
	deptValues := deptField["$in"].(bson.A)
	if len(deptValues) != 2 {
		t.Errorf("Expected 2 department values, got %d", len(deptValues))
	}

	// Check email exists
	emailField := result["email"].(bson.M)
	if emailField["$exists"] != true {
		t.Errorf("Expected email $exists to be true, got %v", emailField["$exists"])
	}
}

func TestFilterBuilder_Build(t *testing.T) {
	builder := Filter()
	result := builder.Build()

	// Should return bson.M type
	_, ok := result.(bson.M)
	if !ok {
		t.Error("Build() should return bson.M type")
	}

	// Should be empty for new builder
	resultMap := result.(bson.M)
	if len(resultMap) != 0 {
		t.Errorf("Expected empty filter, got %d items", len(resultMap))
	}
}

func TestFilterBuilder_MultipleOperationsOnSameField(t *testing.T) {
	// Test that multiple operations on the same field override each other
	builder := Filter().
		GreaterThan("age", 18).
		LessThan("age", 65)

	result := builder.Build().(bson.M)

	// The last operation should win (LessThan)
	ageField := result["age"].(bson.M)
	if _, exists := ageField["$gt"]; exists {
		t.Error("Expected $gt to be overridden by $lt")
	}

	if ageField["$lt"] != 65 {
		t.Errorf("Expected $lt to be 65, got %v", ageField["$lt"])
	}
}
