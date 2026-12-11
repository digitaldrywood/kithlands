package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"testing"
)

func BenchmarkFieldFrame(b *testing.B) {
	g, err := loadGame(fieldShared)
	if err != nil {
		b.Fatal(err)
	}
	f, err := g.newField(fieldShared, "")
	if err != nil {
		b.Fatal(err)
	}
	f.unlock("mira")
	f.unlock("rook")
	for range 50 {
		f.rollGear("", 2)
	}
	v := f.frame(false)
	var buffer bytes.Buffer
	measure := func(b *testing.B) { b.ReportMetric(float64(buffer.Len()), "bytes/frame") }
	b.Run("simulate", func(b *testing.B) {
		for range b.N {
			v = pulse(f, fieldCommand{})
		}
	})
	b.Run("json", func(b *testing.B) {
		for range b.N {
			buffer.Reset()
			if err := json.NewEncoder(&buffer).Encode(v); err != nil {
				b.Fatal(err)
			}
		}
		measure(b)
	})
	b.Run("gzip", func(b *testing.B) {
		z, err := gzip.NewWriterLevel(&buffer, gzip.BestSpeed)
		if err != nil {
			b.Fatal(err)
		}
		for range b.N {
			buffer.Reset()
			z.Reset(&buffer)
			if err = json.NewEncoder(z).Encode(v); err != nil {
				b.Fatal(err)
			}
			if err = z.Close(); err != nil {
				b.Fatal(err)
			}
		}
		measure(b)
	})
}
