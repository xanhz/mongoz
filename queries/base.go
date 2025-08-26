package queries

import (
	"github.com/xanhz/mongoz/hooks"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type basequery struct {
	coll *mongo.Collection
	hook *hooks.HookManager
}

func (q *basequery) Collection() *mongo.Collection {
	return q.coll
}

func (q *basequery) SetHook(hook *hooks.HookManager) {
	q.hook = hook
}

func (q *basequery) GetHook() *hooks.HookManager {
	return q.hook
}
