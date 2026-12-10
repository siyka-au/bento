package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/warpstreamlabs/bento/public/service"
)

// eventLog records the order in which components are built and closed.
type eventLog struct {
	mu     sync.Mutex
	events []string
}

func (l *eventLog) add(e string) {
	l.mu.Lock()
	l.events = append(l.events, e)
	l.mu.Unlock()
}

func (l *eventLog) get() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.events...)
}

type greeterResource struct {
	greeting string
	log      *eventLog
	label    string
}

func (g *greeterResource) Close(ctx context.Context) error {
	g.log.add("close resource " + g.label)
	return nil
}

type greetingInput struct {
	greeting string
	sent     bool
	log      *eventLog
}

func (g *greetingInput) Connect(ctx context.Context) error { return nil }

func (g *greetingInput) Read(ctx context.Context) (*service.Message, service.AckFunc, error) {
	if g.sent {
		return nil, nil, service.ErrEndOfInput
	}
	g.sent = true
	return service.NewMessage([]byte(g.greeting)), func(context.Context, error) error { return nil }, nil
}

func (g *greetingInput) Close(ctx context.Context) error {
	g.log.add("close input")
	return nil
}

// resourceTestEnv registers a "greeter" resource and a "greeting" input that
// reads its greeting from the greeter named by its `greeter` field.
func resourceTestEnv(t *testing.T, log *eventLog) *service.Environment {
	t.Helper()
	env := service.NewEnvironment()

	require.NoError(t, env.RegisterResource("greeter",
		service.NewConfigSpec().Field(service.NewStringField("greeting")),
		func(conf *service.ParsedConfig, mgr *service.Resources) (service.Resource, error) {
			greeting, err := conf.FieldString("greeting")
			if err != nil {
				return nil, err
			}
			log.add("build resource " + mgr.Label())
			return &greeterResource{greeting: greeting, log: log, label: mgr.Label()}, nil
		}))

	require.NoError(t, env.RegisterInput("greeting",
		service.NewConfigSpec().Field(service.NewStringField("greeter")),
		func(conf *service.ParsedConfig, mgr *service.Resources) (service.Input, error) {
			label, err := conf.FieldString("greeter")
			if err != nil {
				return nil, err
			}
			if !mgr.HasResource(label) {
				return nil, errors.New("no greeter " + label)
			}
			var greeting string
			if err := mgr.AccessResource(context.Background(), label, func(r service.Resource) {
				greeting = r.(*greeterResource).greeting
			}); err != nil {
				return nil, err
			}
			log.add("build input")
			return &greetingInput{greeting: greeting, log: log}, nil
		}))

	return env
}

func TestResourceSharedByLabel(t *testing.T) {
	log := &eventLog{}
	b := resourceTestEnv(t, log).NewStreamBuilder()
	require.NoError(t, b.SetLoggerYAML(`level: none`))
	require.NoError(t, b.SetYAML(`
input:
  greeting:
    greeter: hello
resources:
  - label: hello
    greeter:
      greeting: hi there
  - label: other
    greeter:
      greeting: unused
`))

	var got []string
	var mu sync.Mutex
	require.NoError(t, b.AddConsumerFunc(func(ctx context.Context, m *service.Message) error {
		v, err := m.AsBytes()
		require.NoError(t, err)
		mu.Lock()
		got = append(got, string(v))
		mu.Unlock()
		return nil
	}))

	strm, err := b.Build()
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, strm.Run(ctx))

	assert.Equal(t, []string{"hi there"}, got)

	events := log.get()
	require.Len(t, events, 6, "events: %v", events)
	// Resources are built before the input and closed after it.
	assert.ElementsMatch(t, []string{"build resource hello", "build resource other"}, events[:2])
	assert.Equal(t, "build input", events[2])
	assert.Equal(t, "close input", events[3])
	assert.ElementsMatch(t, []string{"close resource hello", "close resource other"}, events[4:])
}

func TestResourceLabelErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		err  string
	}{
		{
			name: "missing label",
			yaml: `
resources:
  - greeter:
      greeting: hi
`,
			err: "label",
		},
		{
			name: "duplicate label",
			yaml: `
cache_resources:
  - label: hello
    memory: {}
resources:
  - label: hello
    greeter:
      greeting: hi
`,
			err: "collides",
		},
		{
			name: "unknown type",
			yaml: `
resources:
  - label: hello
    nope: {}
`,
			err: "nope",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b := resourceTestEnv(t, &eventLog{}).NewStreamBuilder()
			require.NoError(t, b.SetLoggerYAML(`level: none`))
			err := b.AddResourcesYAML(test.yaml)
			if err == nil {
				require.NoError(t, b.AddConsumerFunc(func(context.Context, *service.Message) error { return nil }))
				require.NoError(t, b.AddInputYAML(`generate: { mapping: 'root = ""', count: 1, interval: "" }`))
				_, err = b.Build()
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.err)
		})
	}
}

func TestResourceAccessUnknown(t *testing.T) {
	res := service.MockResources()
	assert.False(t, res.HasResource("nope"))
	assert.Error(t, res.AccessResource(context.Background(), "nope", func(service.Resource) {
		t.Fatal("called for a resource that does not exist")
	}))

	g := &greeterResource{greeting: "hi"}
	res = service.MockResources(service.MockResourcesOptAddResource("hello", g))
	assert.True(t, res.HasResource("hello"))
	require.NoError(t, res.AccessResource(context.Background(), "hello", func(r service.Resource) {
		assert.Same(t, g, r)
	}))
}
