package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConcurrencyTaskAndChannelE2E(t *testing.T) {
	dir := t.TempDir()
	src := `struct Counter {
	value: I64,
}

@Test
func TestChannelProducerConsumer() {
	let ch = NewChannel[I64](2)
	let producer = Spawn(() => {
		var i = 1
		for i <= 50 {
			ch.Send(i)
			i += 1
		}
		ch.Close()
	})
	var sum = 0
	var count = 0
	for count < 50 {
		sum += ch.Recv()
		count += 1
	}
	producer.Join()
	AssertEq(sum, 1275)
	Assert(ch.IsClosed(), "channel should be closed")
	AssertEq(ch.Len(), 0)
}

@Test
func TestMultiWorkerStringsAndMutex() {
	let ch = NewChannel[String](8)
	let counter = NewMutex(Counter{ value: 0 })
	let tasks = NewList[Task]()

	var w = 0
	for w < 4 {
		let wid = w
		let t = Spawn(() => {
			var k = 0
			for k < 5 {
				counter.With { c => c.value += 1 }
				ch.Send("w" + I64ToString(wid))
				k += 1
			}
		})
		tasks.Push(t)
		w += 1
	}

	var received = 0
	for received < 20 {
		let msg = ch.Recv()
		Assert(msg.StartsWith("w"), "message should start with w")
		received += 1
	}
	for t in tasks {
		t.Join()
	}
	GcCollect()
	AssertEq(counter.Get().value, 20)
	AssertEq(ch.Len(), 0)
}
`
	file := filepath.Join(dir, "concurrency_test.lin")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"test", file}, &stdout, &stderr)
	out := stdout.String()
	if code != 0 {
		t.Fatalf("lin test concurrency failed (code %d)\nstdout:\n%s\nstderr:\n%s", code, out, stderr.String())
	}
	for _, want := range []string{
		"PASS TestChannelProducerConsumer",
		"PASS TestMultiWorkerStringsAndMutex",
		"2 passed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, out)
		}
	}
}
