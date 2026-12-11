// Package captcha provides server-side image CAPTCHA generation and
// verification. The service is transport- and framework-neutral.
package captcha

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/big"
	"strings"
	"sync"
	"time"
)

const DefaultAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

var ErrInvalidConfig = errors.New("invalid captcha config")

type Config struct {
	CodeLength int
	Alphabet   string
	TTL        time.Duration
	Width      int
	Height     int
	NoiseLines int
}

func DefaultConfig() Config {
	return Config{
		CodeLength: 4,
		Alphabet:   DefaultAlphabet,
		TTL:        5 * time.Minute,
		Width:      120,
		Height:     40,
		NoiseLines: 6,
	}
}

func (c Config) withDefaults() Config {
	if c.CodeLength == 0 {
		c.CodeLength = 4
	}
	if c.Alphabet == "" {
		c.Alphabet = DefaultAlphabet
	}
	if c.TTL == 0 {
		c.TTL = 5 * time.Minute
	}
	if c.Width == 0 {
		c.Width = 120
	}
	if c.Height == 0 {
		c.Height = 40
	}
	return c
}

func (c Config) validate() error {
	switch {
	case c.CodeLength <= 0 || c.CodeLength > len(c.Alphabet):
		return fmt.Errorf("%w: code length must be between 1 and the alphabet size", ErrInvalidConfig)
	case c.TTL <= 0:
		return fmt.Errorf("%w: ttl must be positive", ErrInvalidConfig)
	case c.Width < 40 || c.Height < 20:
		return fmt.Errorf("%w: image must be at least 40x20", ErrInvalidConfig)
	case c.NoiseLines < 0:
		return fmt.Errorf("%w: noise lines cannot be negative", ErrInvalidConfig)
	default:
		return nil
	}
}

// Record is the server-side state for one CAPTCHA challenge.
type Record struct {
	Answer    string
	ExpiresAt time.Time
}

// Store persists challenge records. Verify must perform lookup, expiry check,
// comparison, and consumption atomically. A Redis implementation must use a
// script or transaction that provides the same guarantee.
type Store interface {
	Save(ctx context.Context, id string, record Record) error
	Verify(ctx context.Context, id, normalizedAnswer string, now time.Time, consume bool) (bool, error)
	Cleanup(ctx context.Context, now time.Time) error
}

type Challenge struct {
	ID    string
	Image string
}

type Service struct {
	cfg   Config
	store Store
}

func NewService(cfg Config, store Store) (*Service, error) {
	cfg = cfg.withDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	if store == nil {
		return nil, fmt.Errorf("%w: store is required", ErrInvalidConfig)
	}
	return &Service{cfg: cfg, store: store}, nil
}

func (s *Service) Generate(ctx context.Context) (Challenge, error) {
	if err := ctx.Err(); err != nil {
		return Challenge{}, err
	}
	answer, err := randomAnswer(s.cfg.CodeLength, s.cfg.Alphabet)
	if err != nil {
		return Challenge{}, fmt.Errorf("generate captcha answer: %w", err)
	}
	id, err := randomID()
	if err != nil {
		return Challenge{}, fmt.Errorf("generate captcha id: %w", err)
	}
	img, err := renderImage(answer, s.cfg)
	if err != nil {
		return Challenge{}, fmt.Errorf("render captcha image: %w", err)
	}
	record := Record{
		Answer:    NormalizeAnswer(answer),
		ExpiresAt: time.Now().Add(s.cfg.TTL),
	}
	if err := s.store.Save(ctx, id, record); err != nil {
		return Challenge{}, fmt.Errorf("save captcha: %w", err)
	}
	return Challenge{
		ID:    id,
		Image: base64.StdEncoding.EncodeToString(img),
	}, nil
}

func (s *Service) Verify(ctx context.Context, id, answer string, consume bool) (bool, error) {
	id = strings.TrimSpace(id)
	answer = NormalizeAnswer(answer)
	if id == "" || answer == "" {
		return false, nil
	}
	return s.store.Verify(ctx, id, answer, time.Now(), consume)
}

// CleanupLoop periodically removes expired records until ctx is cancelled.
// Start it in a goroutine when the selected store does not expire records on
// its own.
func (s *Service) CleanupLoop(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			_ = s.store.Cleanup(ctx, now)
		}
	}
}

func NormalizeAnswer(answer string) string {
	return strings.ToUpper(strings.TrimSpace(answer))
}

func randomAnswer(length int, alphabet string) (string, error) {
	var result strings.Builder
	result.Grow(length)
	limit := big.NewInt(int64(len(alphabet)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		result.WriteByte(alphabet[n.Int64()])
	}
	return result.String(), nil
}

func randomID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func randomInt(max int) (int, error) {
	if max <= 0 {
		return 0, errors.New("random bound must be positive")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}

// MemoryStore is intended for a single process only. It is safe for
// concurrent use, but records disappear on restart and are not shared by
// multiple application instances.
type MemoryStore struct {
	mu      sync.Mutex
	records map[string]Record
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{records: make(map[string]Record)}
}

func (s *MemoryStore) Save(ctx context.Context, id string, record Record) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[id] = record
	return nil
}

func (s *MemoryStore) Verify(ctx context.Context, id, normalizedAnswer string, now time.Time, consume bool) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	record, ok := s.records[id]
	if !ok {
		return false, nil
	}
	if !now.Before(record.ExpiresAt) {
		delete(s.records, id)
		return false, nil
	}
	if record.Answer != normalizedAnswer {
		return false, nil
	}
	if consume {
		delete(s.records, id)
	}
	return true, nil
}

func (s *MemoryStore) Cleanup(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, record := range s.records {
		if !now.Before(record.ExpiresAt) {
			delete(s.records, id)
		}
	}
	return nil
}

// 5x7 bitmap character patterns.
var charPatterns = map[byte][]string{
	'2': {"01110", "10001", "00001", "00110", "01000", "10000", "11111"},
	'3': {"01110", "10001", "00001", "00110", "00001", "10001", "01110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'B': {"11110", "10001", "10001", "11110", "10001", "10001", "11110"},
	'C': {"01110", "10001", "10000", "10000", "10000", "10001", "01110"},
	'D': {"11110", "10001", "10001", "10001", "10001", "10001", "11110"},
	'E': {"11111", "10000", "10000", "11110", "10000", "10000", "11111"},
	'F': {"11111", "10000", "10000", "11110", "10000", "10000", "10000"},
	'G': {"01110", "10001", "10000", "10111", "10001", "10001", "01110"},
	'H': {"10001", "10001", "10001", "11111", "10001", "10001", "10001"},
	'J': {"00111", "00001", "00001", "00001", "00001", "10001", "01110"},
	'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
	'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'N': {"10001", "11001", "10101", "10011", "10001", "10001", "10001"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'S': {"01110", "10001", "10000", "01110", "00001", "10001", "01110"},
	'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
	'V': {"10001", "10001", "10001", "10001", "10001", "01010", "00100"},
	'W': {"10001", "10001", "10001", "10101", "10101", "10101", "01010"},
	'X': {"10001", "10001", "01010", "00100", "01010", "10001", "10001"},
	'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
	'Z': {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
}

func renderImage(answer string, cfg Config) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	background := color.RGBA{R: 245, G: 247, B: 250, A: 255}
	for y := 0; y < cfg.Height; y++ {
		for x := 0; x < cfg.Width; x++ {
			img.Set(x, y, background)
		}
	}

	for i := 0; i < cfg.NoiseLines; i++ {
		x1, err := randomInt(cfg.Width)
		if err != nil {
			return nil, err
		}
		y1, err := randomInt(cfg.Height)
		if err != nil {
			return nil, err
		}
		x2, err := randomInt(cfg.Width)
		if err != nil {
			return nil, err
		}
		y2, err := randomInt(cfg.Height)
		if err != nil {
			return nil, err
		}
		shade := i % 6
		lineColor := color.RGBA{
			R: uint8(180 + shade*8),
			G: uint8(190 + shade*4),
			B: uint8(200 + shade*3),
			A: 255,
		}
		drawLine(img, x1, y1, x2, y2, lineColor)
	}

	step := cfg.Width / (len(answer) + 1)
	if step <= 0 {
		return nil, errors.New("captcha image is too narrow for the answer")
	}
	for i := 0; i < len(answer); i++ {
		jitter, err := randomInt(8)
		if err != nil {
			return nil, err
		}
		x := step*(i+1) - 2
		charColor := color.RGBA{
			R: uint8(30 + (i%6)*18),
			G: uint8(60 + (i%6)*12),
			B: uint8(120 + (i%6)*10),
			A: 255,
		}
		drawChar(img, answer[i], x, 8+jitter, charColor)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 int, c color.Color) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx, sy := 1, 1
	if x1 > x2 {
		sx = -1
	}
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy
	for {
		if image.Pt(x1, y1).In(img.Bounds()) {
			img.Set(x1, y1, c)
		}
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

func drawChar(img *image.RGBA, ch byte, x, y int, c color.Color) {
	pattern, ok := charPatterns[ch]
	if !ok {
		return
	}
	for row, line := range pattern {
		for col, bit := range line {
			if bit != '1' {
				continue
			}
			px, py := x+col, y+row
			if image.Pt(px, py).In(img.Bounds()) {
				img.Set(px, py, c)
			}
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
