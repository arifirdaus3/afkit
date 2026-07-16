package aflog

import (
	"context"
	"sync"
)

type fieldsKey struct{}

type fieldBag struct {
	mu     sync.Mutex
	fields []KeyValue
}

func (b *fieldBag) set(kv ...KeyValue) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, v := range kv {
		replaced := false
		for i := range b.fields {
			if b.fields[i].Key == v.Key {
				b.fields[i] = v
				replaced = true
				break
			}
		}
		if !replaced {
			b.fields = append(b.fields, v)
		}
	}
}

func (b *fieldBag) snapshot() []KeyValue {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.fields) == 0 {
		return nil
	}
	out := make([]KeyValue, len(b.fields))
	copy(out, b.fields)
	return out
}

func bagFrom(ctx context.Context) *fieldBag {
	b, _ := ctx.Value(fieldsKey{}).(*fieldBag)
	return b
}

func With(ctx context.Context, kv ...KeyValue) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	b := bagFrom(ctx)
	if b == nil {
		b = &fieldBag{}
		ctx = context.WithValue(ctx, fieldsKey{}, b)
	}
	if len(kv) > 0 {
		b.set(kv...)
	}
	return ctx
}

func contextKeyValues(ctx context.Context) []KeyValue {
	if ctx == nil {
		return nil
	}
	b := bagFrom(ctx)
	if b == nil {
		return nil
	}
	return b.snapshot()
}
