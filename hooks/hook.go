package hooks

import "context"

type PreHookSubscriber func(ctx context.Context, query any) (context.Context, error)
type PostHookSubscriber func(ctx context.Context, query any, result any) (context.Context, error)

type HookManager struct {
	pre  map[string][]PreHookSubscriber
	post map[string][]PostHookSubscriber
}

func New() *HookManager {
	return &HookManager{
		pre:  make(map[string][]PreHookSubscriber),
		post: make(map[string][]PostHookSubscriber),
	}
}

func (h *HookManager) Pre(event string, subscriber PreHookSubscriber) {
	h.pre[event] = append(h.pre[event], subscriber)
}

func (h *HookManager) Post(event string, subscriber PostHookSubscriber) {
	h.post[event] = append(h.post[event], subscriber)
}

func (h *HookManager) ExecPre(event string, ctx context.Context, query any) (context.Context, error) {
	var err error
	for _, subscriber := range h.pre[event] {
		ctx, err = subscriber(ctx, query)
		if err != nil {
			break
		}
	}
	return ctx, err
}

func (h *HookManager) ExecPost(event string, ctx context.Context, query any, result any) (context.Context, error) {
	var err error
	for _, subscriber := range h.post[event] {
		ctx, err = subscriber(ctx, query, result)
		if err != nil {
			break
		}
	}
	return ctx, err
}
