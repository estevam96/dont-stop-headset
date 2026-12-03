package signal

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"time"
)

const (
	ModeSine    = "sine"
	ModeNoise   = "noise"
	ModeSilence = "silence"
)

// Params describes how to synthesize a keep-alive or test stereo audio pulse.
type Params struct {
	Mode       string
	Frequency  float64
	GainDB     float64
	SampleRate uint32
	Duration   time.Duration
	Fade       time.Duration
}

// GenerateStereoF32 synthesizes stereo interleaved float32 PCM samples with a Hann fade-in/out envelope.
func GenerateStereoF32(p Params) ([]float32, error) {
	if p.SampleRate == 0 {
		return nil, fmt.Errorf("sample rate must be > 0")
	}
	if p.Duration <= 0 {
		return nil, fmt.Errorf("duration must be > 0")
	}

	totalFrames := int(math.Round(p.Duration.Seconds() * float64(p.SampleRate)))
	if totalFrames < 2 {
		totalFrames = 2
	}

	fadeFrames := int(math.Round(p.Fade.Seconds() * float64(p.SampleRate)))
	if fadeFrames > totalFrames/2 {
		fadeFrames = totalFrames / 2
	}
	if fadeFrames < 1 {
		fadeFrames = 1
	}

	amp := math.Pow(10.0, p.GainDB/20.0)
	if amp > 1.0 {
		amp = 1.0
	} else if amp < 0 {
		amp = 0
	}

	out := make([]float32, totalFrames*2)

	rng := rand.New(rand.NewSource(42))
	var lpState float64
	// Simple 1-pole low-pass around ~500 Hz for gentle noise mode.
	alpha := 2.0 * math.Pi * 500.0 / (2.0*math.Pi*500.0 + float64(p.SampleRate))

	for i := 0; i < totalFrames; i++ {
		var sample float64
		switch p.Mode {
		case ModeSine, "":
			t := float64(i) / float64(p.SampleRate)
			sample = amp * math.Sin(2.0*math.Pi*p.Frequency*t)
		case ModeNoise:
			white := rng.Float64()*2.0 - 1.0
			lpState += alpha * (white - lpState)
			// Boost slightly after 1-pole attenuation so RMS stays near target GainDB.
			sample = amp * math.Max(-1.0, math.Min(1.0, lpState*3.0))
		case ModeSilence:
			// Non-zero tiny alternating dither so DACs/OS mixers register active frames.
			ditherAmp := math.Max(amp*0.1, 1e-5)
			if i%2 == 0 {
				sample = ditherAmp
			} else {
				sample = -ditherAmp
			}
		default:
			return nil, fmt.Errorf("unsupported signal mode: %q", p.Mode)
		}

		env := hannEnvelope(i, totalFrames, fadeFrames)
		v := float32(sample * env)
		out[i*2] = v
		out[i*2+1] = v
	}

	return out, nil
}

// hannEnvelope guarantees exact 0.0 at index 0 and totalFrames-1 to avoid clicks/pops.
func hannEnvelope(idx, totalFrames, fadeFrames int) float64 {
	if idx == 0 || idx == totalFrames-1 {
		return 0.0
	}
	if idx < fadeFrames {
		// Raised cosine ramp 0 -> 1 over fadeFrames.
		return 0.5 * (1.0 - math.Cos(math.Pi*float64(idx)/float64(fadeFrames)))
	}
	distFromEnd := (totalFrames - 1) - idx
	if distFromEnd < fadeFrames {
		return 0.5 * (1.0 - math.Cos(math.Pi*float64(distFromEnd)/float64(fadeFrames)))
	}
	return 1.0
}

// Float32ToLEBytes converts float32 PCM samples into little-endian bytes for malgo FormatF32.
func Float32ToLEBytes(samples []float32) []byte {
	buf := make([]byte, len(samples)*4)
	for i, s := range samples {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(s))
	}
	return buf
}

// GeneratePulseBytes builds a ready-to-play little-endian float32 PCM buffer from Params.
func GeneratePulseBytes(p Params) ([]byte, error) {
	samples, err := GenerateStereoF32(p)
	if err != nil {
		return nil, err
	}
	return Float32ToLEBytes(samples), nil
}

// GenerateAudibleTestPulse builds a gentle audible 440 Hz tone (-24 dBFS, 300ms) for routing checks.
func GenerateAudibleTestPulse(sampleRate uint32) ([]byte, error) {
	if sampleRate == 0 {
		sampleRate = 48000
	}
	return GeneratePulseBytes(Params{
		Mode:       ModeSine,
		Frequency:  440.0,
		GainDB:     -24.0,
		SampleRate: sampleRate,
		Duration:   300 * time.Millisecond,
		Fade:       30 * time.Millisecond,
	})
}
