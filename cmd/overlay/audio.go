package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 44100

type soundFX struct {
	ctx  *audio.Context
	once sync.Once
}

func newSoundFX() *soundFX {
	return &soundFX{}
}

func (s *soundFX) ensure() {
	s.once.Do(func() {
		if audio.CurrentContext() != nil {
			s.ctx = audio.CurrentContext()
		} else {
			s.ctx = audio.NewContext(sampleRate)
		}
	})
}

func (s *soundFX) playTone(freq float64, durSec float64, vol float64) {
	s.ensure()
	if s.ctx == nil {
		return
	}
	nSamples := int(float64(sampleRate) * durSec)
	buf := bytes.NewBuffer(make([]byte, 0, nSamples*4))
	for i := 0; i < nSamples; i++ {
		t := float64(i) / float64(sampleRate)
		env := 1.0 - (t / durSec)
		sample := int16(math.Sin(2*math.Pi*freq*t) * env * vol * 32767.0)
		_ = binary.Write(buf, binary.LittleEndian, sample)
		_ = binary.Write(buf, binary.LittleEndian, sample)
	}
	p := s.ctx.NewPlayerFromBytes(buf.Bytes())
	p.Play()
}

func (s *soundFX) PlayTruckArrive(enabled bool) {
	if !enabled {
		return
	}
	go s.playTone(523.25, 0.11, 0.15)
}

func (s *soundFX) PlayFloorDone(enabled bool) {
	if !enabled {
		return
	}
	go s.playTone(659.25, 0.14, 0.15)
}

func (s *soundFX) PlayInaugurate(enabled bool) {
	if !enabled {
		return
	}
	go func() {
		s.playTone(523.25, 0.12, 0.16)
		s.playTone(783.99, 0.22, 0.18)
	}()
}

// PlayFloorFailed plays a subtle two-note alert when a trial or study fails.
func (s *soundFX) PlayFloorFailed(enabled bool) {
	if !enabled {
		return
	}
	go func() {
		s.playTone(246.94, 0.12, 0.14)
		s.playTone(185.00, 0.18, 0.14)
	}()
}
