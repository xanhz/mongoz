package builders

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestUpdate(t *testing.T) {
	builder := Update()

	if builder == nil {
		t.Error("Update() should return a non-nil UpdateBuilder")
		return
	}

	if builder.update == nil {
		t.Error("UpdateBuilder should have initialized update map")
		return
	}

	if len(builder.update) != 0 {
		t.Error("UpdateBuilder should start with empty update map")
	}
}

func TestUpdateBuilder_Set(t *testing.T) {
	tests := []struct {
		name     string
		field    string
		value    interface{}
		expected interface{}
	}{
		{
			name:     "set string value",
			field:    "name",
			value:    "John",
			expected: "John",
		},
		{
			name:     "set integer value",
			field:    "age",
			value:    30,
			expected: 30,
		},
		{
			name:     "set boolean value",
			field:    "active",
			value:    true,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := Update().Set(tt.field, tt.value)
			result := builder.Build().(bson.M)

			setOp, exists := result["$set"]
			if !exists {
				t.Error("Expected $set operation to exist")
				return
			}

			setFields := setOp.(bson.M)
			if setFields[tt.field] != tt.expected {
				t.Errorf("Expected %v for field %s, got %v", tt.expected, tt.field, setFields[tt.field])
			}
		})
	}
}

func TestUpdateBuilder_SetFields(t *testing.T) {
	fields := bson.M{
		"name": "John",
		"age":  30,
		"city": "New York",
	}

	builder := Update().SetFields(fields)
	result := builder.Build().(bson.M)

	setOp := result["$set"].(bson.M)

	for field, expected := range fields {
		if setOp[field] != expected {
			t.Errorf("Expected %v for field %s, got %v", expected, field, setOp[field])
		}
	}
}

func TestUpdateBuilder_SetChaining(t *testing.T) {
	builder := Update().
		Set("name", "John").
		Set("age", 30).
		Set("city", "New York")

	result := builder.Build().(bson.M)
	setOp := result["$set"].(bson.M)

	expected := map[string]interface{}{
		"name": "John",
		"age":  30,
		"city": "New York",
	}

	for field, expectedValue := range expected {
		if setOp[field] != expectedValue {
			t.Errorf("Expected %v for field %s, got %v", expectedValue, field, setOp[field])
		}
	}
}

func TestUpdateBuilder_Unset(t *testing.T) {
	builder := Update().Unset("oldField")
	result := builder.Build().(bson.M)

	unsetOp, exists := result["$unset"]
	if !exists {
		t.Error("Expected $unset operation to exist")
		return
	}

	unsetFields := unsetOp.(bson.M)
	if unsetFields["oldField"] != "" {
		t.Errorf("Expected empty string for unset field, got %v", unsetFields["oldField"])
	}
}

func TestUpdateBuilder_UnsetFields(t *testing.T) {
	fields := []string{"field1", "field2", "field3"}
	builder := Update().UnsetFields(fields...)
	result := builder.Build().(bson.M)

	unsetOp := result["$unset"].(bson.M)

	for _, field := range fields {
		if unsetOp[field] != "" {
			t.Errorf("Expected empty string for unset field %s, got %v", field, unsetOp[field])
		}
	}
}

func TestUpdateBuilder_Inc(t *testing.T) {
	builder := Update().Inc("counter", 1)
	result := builder.Build().(bson.M)

	incOp, exists := result["$inc"]
	if !exists {
		t.Error("Expected $inc operation to exist")
		return
	}

	incFields := incOp.(bson.M)
	if incFields["counter"] != 1 {
		t.Errorf("Expected 1 for counter increment, got %v", incFields["counter"])
	}
}

func TestUpdateBuilder_IncFields(t *testing.T) {
	fields := bson.M{
		"counter":   1,
		"views":     10,
		"downloads": -1,
	}

	builder := Update().IncFields(fields)
	result := builder.Build().(bson.M)

	incOp := result["$inc"].(bson.M)

	for field, expected := range fields {
		if incOp[field] != expected {
			t.Errorf("Expected %v for field %s, got %v", expected, field, incOp[field])
		}
	}
}

func TestUpdateBuilder_Mul(t *testing.T) {
	builder := Update().Mul("price", 1.1)
	result := builder.Build().(bson.M)

	mulOp, exists := result["$mul"]
	if !exists {
		t.Error("Expected $mul operation to exist")
		return
	}

	mulFields := mulOp.(bson.M)
	if mulFields["price"] != 1.1 {
		t.Errorf("Expected 1.1 for price multiplication, got %v", mulFields["price"])
	}
}

func TestUpdateBuilder_MulFields(t *testing.T) {
	fields := bson.M{
		"price":    1.1,
		"quantity": 2,
		"weight":   0.5,
	}

	builder := Update().MulFields(fields)
	result := builder.Build().(bson.M)

	mulOp := result["$mul"].(bson.M)

	for field, expected := range fields {
		if mulOp[field] != expected {
			t.Errorf("Expected %v for field %s, got %v", expected, field, mulOp[field])
		}
	}
}

func TestUpdateBuilder_Min(t *testing.T) {
	builder := Update().Min("score", 100)
	result := builder.Build().(bson.M)

	minOp, exists := result["$min"]
	if !exists {
		t.Error("Expected $min operation to exist")
		return
	}

	minFields := minOp.(bson.M)
	if minFields["score"] != 100 {
		t.Errorf("Expected 100 for score minimum, got %v", minFields["score"])
	}
}

func TestUpdateBuilder_MinFields(t *testing.T) {
	fields := bson.M{
		"score":       100,
		"temperature": 20.5,
		"level":       1,
	}

	builder := Update().MinFields(fields)
	result := builder.Build().(bson.M)

	minOp := result["$min"].(bson.M)

	for field, expected := range fields {
		if minOp[field] != expected {
			t.Errorf("Expected %v for field %s, got %v", expected, field, minOp[field])
		}
	}
}

func TestUpdateBuilder_Max(t *testing.T) {
	builder := Update().Max("highScore", 1000)
	result := builder.Build().(bson.M)

	maxOp, exists := result["$max"]
	if !exists {
		t.Error("Expected $max operation to exist")
		return
	}

	maxFields := maxOp.(bson.M)
	if maxFields["highScore"] != 1000 {
		t.Errorf("Expected 1000 for highScore maximum, got %v", maxFields["highScore"])
	}
}

func TestUpdateBuilder_MaxFields(t *testing.T) {
	fields := bson.M{
		"highScore": 1000,
		"maxTemp":   45.5,
		"maxLevel":  10,
	}

	builder := Update().MaxFields(fields)
	result := builder.Build().(bson.M)

	maxOp := result["$max"].(bson.M)

	for field, expected := range fields {
		if maxOp[field] != expected {
			t.Errorf("Expected %v for field %s, got %v", expected, field, maxOp[field])
		}
	}
}

func TestUpdateBuilder_CurrentDate(t *testing.T) {
	builder := Update().CurrentDate("lastModified")
	result := builder.Build().(bson.M)

	currentDateOp, exists := result["$currentDate"]
	if !exists {
		t.Error("Expected $currentDate operation to exist")
		return
	}

	currentDateFields := currentDateOp.(bson.M)
	if currentDateFields["lastModified"] != true {
		t.Errorf("Expected true for lastModified currentDate, got %v", currentDateFields["lastModified"])
	}
}

func TestUpdateBuilder_CurrentDateFields(t *testing.T) {
	fields := []string{"lastModified", "updatedAt", "touchedAt"}
	builder := Update().CurrentDateFields(fields...)
	result := builder.Build().(bson.M)

	currentDateOp := result["$currentDate"].(bson.M)

	for _, field := range fields {
		if currentDateOp[field] != true {
			t.Errorf("Expected true for currentDate field %s, got %v", field, currentDateOp[field])
		}
	}
}

func TestUpdateBuilder_Push(t *testing.T) {
	builder := Update().Push("tags", "important")
	result := builder.Build().(bson.M)

	pushOp, exists := result["$push"]
	if !exists {
		t.Error("Expected $push operation to exist")
		return
	}

	pushFields := pushOp.(bson.M)
	if pushFields["tags"] != "important" {
		t.Errorf("Expected 'important' for tags push, got %v", pushFields["tags"])
	}
}

func TestUpdateBuilder_Pull(t *testing.T) {
	builder := Update().Pull("tags", "obsolete")
	result := builder.Build().(bson.M)

	pullOp, exists := result["$pull"]
	if !exists {
		t.Error("Expected $pull operation to exist")
		return
	}

	pullFields := pullOp.(bson.M)
	if pullFields["tags"] != "obsolete" {
		t.Errorf("Expected 'obsolete' for tags pull, got %v", pullFields["tags"])
	}
}

func TestUpdateBuilder_AddToSet(t *testing.T) {
	builder := Update().AddToSet("uniqueTags", "unique")
	result := builder.Build().(bson.M)

	addToSetOp, exists := result["$addToSet"]
	if !exists {
		t.Error("Expected $addToSet operation to exist")
		return
	}

	addToSetFields := addToSetOp.(bson.M)
	if addToSetFields["uniqueTags"] != "unique" {
		t.Errorf("Expected 'unique' for uniqueTags addToSet, got %v", addToSetFields["uniqueTags"])
	}
}

func TestUpdateBuilder_PopFirst(t *testing.T) {
	builder := Update().PopFirst("queue")
	result := builder.Build().(bson.M)

	popOp, exists := result["$pop"]
	if !exists {
		t.Error("Expected $pop operation to exist")
		return
	}

	popFields := popOp.(bson.M)
	if popFields["queue"] != -1 {
		t.Errorf("Expected -1 for queue popFirst, got %v", popFields["queue"])
	}
}

func TestUpdateBuilder_PopLast(t *testing.T) {
	builder := Update().PopLast("stack")
	result := builder.Build().(bson.M)

	popOp, exists := result["$pop"]
	if !exists {
		t.Error("Expected $pop operation to exist")
		return
	}

	popFields := popOp.(bson.M)
	if popFields["stack"] != 1 {
		t.Errorf("Expected 1 for stack popLast, got %v", popFields["stack"])
	}
}

func TestUpdateBuilder_UpdateDoc(t *testing.T) {
	customUpdate := bson.M{
		"$set": bson.M{"name": "Custom"},
		"$inc": bson.M{"counter": 5},
	}

	builder := Update().UpdateDoc(customUpdate)
	result := builder.Build().(bson.M)

	// Should completely replace the update document
	if result["$set"].(bson.M)["name"] != "Custom" {
		t.Error("Expected custom update document to be set")
	}

	if result["$inc"].(bson.M)["counter"] != 5 {
		t.Error("Expected custom update document to be set")
	}
}

func TestUpdateBuilder_Build(t *testing.T) {
	builder := Update()
	result := builder.Build()

	// Should return bson.M type
	_, ok := result.(bson.M)
	if !ok {
		t.Error("Build() should return bson.M type")
	}

	// Should be empty for new builder
	resultMap := result.(bson.M)
	if len(resultMap) != 0 {
		t.Errorf("Expected empty update, got %d items", len(resultMap))
	}
}

func TestUpdateBuilder_ComplexUpdate(t *testing.T) {
	// Test a complex update combining multiple operations
	builder := Update().
		Set("name", "John").
		Inc("age", 1).
		Push("tags", "adult").
		Unset("temporary").
		CurrentDate("lastModified")

	result := builder.Build().(bson.M)

	// Check $set
	setOp := result["$set"].(bson.M)
	if setOp["name"] != "John" {
		t.Errorf("Expected name to be 'John', got %v", setOp["name"])
	}

	// Check $inc
	incOp := result["$inc"].(bson.M)
	if incOp["age"] != 1 {
		t.Errorf("Expected age increment to be 1, got %v", incOp["age"])
	}

	// Check $push
	pushOp := result["$push"].(bson.M)
	if pushOp["tags"] != "adult" {
		t.Errorf("Expected tags push to be 'adult', got %v", pushOp["tags"])
	}

	// Check $unset
	unsetOp := result["$unset"].(bson.M)
	if unsetOp["temporary"] != "" {
		t.Errorf("Expected temporary unset to be empty string, got %v", unsetOp["temporary"])
	}

	// Check $currentDate
	currentDateOp := result["$currentDate"].(bson.M)
	if currentDateOp["lastModified"] != true {
		t.Errorf("Expected lastModified currentDate to be true, got %v", currentDateOp["lastModified"])
	}
}

func TestUpdateBuilder_MultipleOperationsOnSameOperator(t *testing.T) {
	// Test multiple operations on the same operator (should accumulate)
	builder := Update().
		Set("name", "John").
		Set("age", 30).
		Inc("counter", 1).
		Inc("views", 10)

	result := builder.Build().(bson.M)

	// Check $set has both fields
	setOp := result["$set"].(bson.M)
	if len(setOp) != 2 {
		t.Errorf("Expected 2 set operations, got %d", len(setOp))
	}

	if setOp["name"] != "John" {
		t.Errorf("Expected name to be 'John', got %v", setOp["name"])
	}

	if setOp["age"] != 30 {
		t.Errorf("Expected age to be 30, got %v", setOp["age"])
	}

	// Check $inc has both fields
	incOp := result["$inc"].(bson.M)
	if len(incOp) != 2 {
		t.Errorf("Expected 2 inc operations, got %d", len(incOp))
	}

	if incOp["counter"] != 1 {
		t.Errorf("Expected counter to be 1, got %v", incOp["counter"])
	}

	if incOp["views"] != 10 {
		t.Errorf("Expected views to be 10, got %v", incOp["views"])
	}
}
