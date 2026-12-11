package captcha

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGenerateAndVerifyOnce(t *testing.T) {
	service, store := newTestService(t)
	challenge, err := service.Generate(context.Background())
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if challenge.ID == "" || challenge.Image == "" {
		t.Fatal("Generate() returned an incomplete challenge")
	}
	imageBytes, err := base64.StdEncoding.DecodeString(challenge.Image)
	if err != nil {
		t.Fatalf("decode image: %v", err)
	}
	if !bytes.HasPrefix(imageBytes, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatal("generated image is not a PNG")
	}

	answer := storedAnswer(t, store, challenge.ID)
	ok, err := service.Verify(context.Background(), challenge.ID, " "+strings.ToLower(answer)+" ", true)
	if err != nil || !ok {
		t.Fatalf("first Verify() = (%v, %v), want (true, nil)", ok, err)
	}
	ok, err = service.Verify(context.Background(), challenge.ID, answer, true)
	if err != nil || ok {
		t.Fatalf("second Verify() = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestWrongAnswerDoesNotConsume(t *testing.T) {
	service, store := newTestService(t)
	challenge, err := service.Generate(context.Background())
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	answer := storedAnswer(t, store, challenge.ID)

	ok, err := service.Verify(context.Background(), challenge.ID, "WRONG", false)
	if err != nil || ok {
		t.Fatalf("wrong Verify() = (%v, %v), want (false, nil)", ok, err)
	}
	ok, err = service.Verify(context.Background(), challenge.ID, answer, true)
	if err != nil || !ok {
		t.Fatalf("correct Verify() = (%v, %v), want (true, nil)", ok, err)
	}
}

func TestExpiredRecordIsRejectedAndRemoved(t *testing.T) {
	_, store := newTestService(t)
	ctx := context.Background()
	if err := store.Save(ctx, "expired", Record{
		Answer:    "ABCD",
		ExpiresAt: time.Now().Add(-time.Second),
	}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	ok, err := store.Verify(ctx, "expired", "ABCD", time.Now(), true)
	if err != nil || ok {
		t.Fatalf("Verify() = (%v, %v), want (false, nil)", ok, err)
	}
	if _, exists := store.records["expired"]; exists {
		t.Fatal("expired record was not removed")
	}
}

func TestConcurrentVerificationHasOneWinner(t *testing.T) {
	service, store := newTestService(t)
	challenge, err := service.Generate(context.Background())
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	answer := storedAnswer(t, store, challenge.ID)

	const workers = 32
	start := make(chan struct{})
	var successes atomic.Int32
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			ok, verifyErr := service.Verify(context.Background(), challenge.ID, answer, true)
			if verifyErr != nil {
				t.Errorf("Verify() error = %v", verifyErr)
				return
			}
			if ok {
				successes.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("successful verifications = %d, want 1", got)
	}
}

func TestCleanupRemovesOnlyExpiredRecords(t *testing.T) {
	_, store := newTestService(t)
	ctx := context.Background()
	now := time.Now()
	if err := store.Save(ctx, "expired", Record{Answer: "OLD", ExpiresAt: now.Add(-time.Second)}); err != nil {
		t.Fatalf("Save(expired) error = %v", err)
	}
	if err := store.Save(ctx, "active", Record{Answer: "NEW", ExpiresAt: now.Add(time.Minute)}); err != nil {
		t.Fatalf("Save(active) error = %v", err)
	}
	if err := store.Cleanup(ctx, now); err != nil {
		t.Fatalf("Cleanup() error = %v", err)
	}
	if _, exists := store.records["expired"]; exists {
		t.Fatal("expired record remains after cleanup")
	}
	if _, exists := store.records["active"]; !exists {
		t.Fatal("active record was removed by cleanup")
	}
}

func newTestService(t *testing.T) (*Service, *MemoryStore) {
	t.Helper()
	store := NewMemoryStore()
	service, err := NewService(DefaultConfig(), store)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	return service, store
}

func storedAnswer(t *testing.T, store *MemoryStore, id string) string {
	t.Helper()
	store.mu.Lock()
	defer store.mu.Unlock()
	record, ok := store.records[id]
	if !ok {
		t.Fatalf("record %q not found", id)
	}
	return record.Answer
}
