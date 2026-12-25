package game

import (
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
)

type soundMsg string

// pentatonic pitch for a box count: pushing a box up the ladder is
// audible, so +1 +1 +1 climbs and pulling back down descends.
func countFreq(base float64, count int) float64 {
	steps := []int{0, 2, 4, 7, 9, 12, 14, 16, 19, 21, 24}
	if count < 0 {
		count = 0
	}
	if count >= len(steps) {
		count = len(steps) - 1
	}
	return base * math.Pow(2, float64(steps[count])/12)
}

type note struct {
	freq float64
	dur  time.Duration
	vol  float64
}

// playNotes renders a short sine-with-harmonic arpeggio.
func playNotes(notes []note) {
	sr := beep.SampleRate(44100)
	total := 0
	for _, n := range notes {
		total += int(sr.N(n.dur))
	}
	i := 0
	streamer := beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		for j := range samples {
			if i >= total {
				return j, false
			}
			// find current note
			acc, cur, local := 0, notes[len(notes)-1], 0
			for _, n := range notes {
				d := int(sr.N(n.dur))
				if i < acc+d {
					cur, local = n, i-acc
					break
				}
				acc += d
			}
			t := float64(local) / float64(sr)
			decay := math.Exp(-6 * t)
			val := (math.Sin(2*math.Pi*cur.freq*t) + 0.35*math.Sin(4*math.Pi*cur.freq*t)) * cur.vol * decay
			samples[j][0] = val
			samples[j][1] = val
			i++
		}
		return len(samples), true
	})
	speaker.Play(streamer)
}

func playProceduralSound(sound string) {
	// Sounds may carry a box count ("push:2") for pitch.
	name, count := sound, 0
	if i := strings.LastIndex(sound, ":"); i >= 0 {
		if n, err := strconv.Atoi(sound[i+1:]); err == nil {
			name, count = sound[:i], n
		}
	}
	switch name {
	case "push":
		playNotes([]note{{countFreq(330, count), 140 * time.Millisecond, 0.16}})
		return
	case "pull":
		playNotes([]note{{countFreq(330, count), 140 * time.Millisecond, 0.13}})
		return
	case "merge":
		playNotes([]note{
			{countFreq(330, count-1), 90 * time.Millisecond, 0.15},
			{countFreq(330, count), 200 * time.Millisecond, 0.18},
		})
		return
	case "unlock":
		playNotes([]note{
			{660, 90 * time.Millisecond, 0.14},
			{880, 90 * time.Millisecond, 0.14},
			{1320, 220 * time.Millisecond, 0.16},
		})
		return
	case "door":
		playNotes([]note{
			{523, 110 * time.Millisecond, 0.13},
			{784, 110 * time.Millisecond, 0.13},
			{1046, 260 * time.Millisecond, 0.15},
		})
		return
	}
	sound = name
	sr := beep.SampleRate(44100)
	var streamer beep.Streamer

	switch sound {
	case "creak":
		// A low frequency square wave with some decay
		freq := 100.0
		duration := time.Millisecond * 300
		numSamples := int(sr.N(duration))
		i := 0
		streamer = beep.StreamerFunc(func(samples [][2]float64) (n int, ok bool) {
			for j := range samples {
				if i >= numSamples {
					return j, false
				}
				// Square wave
				val := 0.1
				if math.Sin(2*math.Pi*freq*float64(i)/float64(sr)) < 0 {
					val = -0.1
				}
				// Decay
				decay := 1.0 - float64(i)/float64(numSamples)
				samples[j][0] = val * decay
				samples[j][1] = val * decay
				i++
			}
			return len(samples), true
		})
	case "walk":
		// A short low frequency thump
		freq := 50.0
		duration := time.Millisecond * 50
		numSamples := int(sr.N(duration))
		i := 0
		streamer = beep.StreamerFunc(func(samples [][2]float64) (n int, ok bool) {
			for j := range samples {
				if i >= numSamples {
					return j, false
				}
				// Sine wave
				val := math.Sin(2*math.Pi*freq*float64(i)/float64(sr)) * 0.1
				// Decay
				decay := 1.0 - float64(i)/float64(numSamples)
				samples[j][0] = val * decay
				samples[j][1] = val * decay
				i++
			}
			return len(samples), true
		})
	case "splash":
		// White noise with decay
		duration := time.Millisecond * 400
		numSamples := int(sr.N(duration))
		i := 0
		streamer = beep.StreamerFunc(func(samples [][2]float64) (n int, ok bool) {
			for j := range samples {
				if i >= numSamples {
					return j, false
				}
				val := (rand.Float64()*2 - 1) * 0.1
				// Decay
				decay := 1.0 - float64(i)/float64(numSamples)
				samples[j][0] = val * decay
				samples[j][1] = val * decay
				i++
			}
			return len(samples), true
		})
	case "push":
		// A longer wooden scraping sound with some resonance
		duration := time.Millisecond * 500
		numSamples := int(sr.N(duration))
		i := 0
		// Base resonance frequency (simulating wooden box's hollow body)
		baseFreq := 150.0
		// Adding some irregular noise and scraping pulses
		streamer = beep.StreamerFunc(func(samples [][2]float64) (n int, ok bool) {
			for j := range samples {
				if i >= numSamples {
					return j, false
				}
				// Time normalized to 0-1
				t := float64(i) / float64(numSamples)
				// Decay
				decay := 1.0 - t
				// Base wooden resonance (sine wave with slight frequency shift)
				resonance := math.Sin(2*math.Pi*(baseFreq+5*math.Sin(2*math.Pi*10.0*t))*float64(i)/float64(sr)) * 0.08
				// Scraping noise (higher frequency noise pulses)
				scraping := (rand.Float64()*2 - 1) * 0.05
				// Modulate scraping to create a "grainy" texture
				if math.Sin(2*math.Pi*200.0*t) < 0.5 {
					scraping *= 0.2
				}
				val := (resonance + scraping) * decay
				samples[j][0] = val
				samples[j][1] = val
				i++
			}
			return len(samples), true
		})
	default:
		return
	}

	speaker.Play(streamer)
}

func playSound(sound string) tea.Cmd {
	return func() tea.Msg {
		playProceduralSound(sound)
		return soundMsg(sound)
	}
}
