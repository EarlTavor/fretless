package audio

import (
	"math"

	domainsettings "fretless/internal/domain/settings"
)

const (
	autoSwitchMarginDB  = 6.0
	autoSwitchFloorDB   = -65.0
	autoSwitchHoldHops  = 4
	autoSilenceRMSSqEps = 1e-10
)

// ChannelExtractor extracts a mono float32 hop from interleaved PCM using settings.ChannelMode.
type ChannelExtractor struct {
	activeChannel int // 0 = left, 1 = right
	switchStreak  int
}

// NewChannelExtractor constructs a ChannelExtractor defaulting to channel 0 (left).
func NewChannelExtractor() *ChannelExtractor {
	return &ChannelExtractor{}
}

// Reset restores auto-channel selection state back to channel 0.
func (c *ChannelExtractor) Reset() {
	c.activeChannel = 0
	c.switchStreak = 0
}

// Extract writes mono samples into outMono from interleaved PCM with zero allocations.
func (c *ChannelExtractor) Extract(interleaved, outMono []float32, channels int, mode domainsettings.ChannelMode) {
	if channels <= 1 {
		copy(outMono, interleaved)
		return
	}

	frames := min(len(outMono), len(interleaved)/channels)
	selected := c.selectChannel(interleaved, frames, channels, mode)

	switch selected {
	case 0:
		for i := range frames {
			outMono[i] = interleaved[i*channels]
		}
	case 1:
		for i := range frames {
			outMono[i] = interleaved[i*channels+1]
		}
	default:
		for i := range frames {
			base := i * channels
			outMono[i] = (interleaved[base] + interleaved[base+1]) * 0.5
		}
	}
}

func (c *ChannelExtractor) selectChannel(interleaved []float32, frames, channels int, mode domainsettings.ChannelMode) int {
	switch mode {
	case domainsettings.ChannelLeft:
		return 0
	case domainsettings.ChannelRight:
		return 1
	case domainsettings.ChannelMonoMix:
		return -1
	case domainsettings.ChannelAuto:
		return c.updateAutoChannel(interleaved, frames, channels)
	}

	return c.updateAutoChannel(interleaved, frames, channels)
}

func (c *ChannelExtractor) updateAutoChannel(interleaved []float32, frames, channels int) int {
	if frames == 0 {
		return c.activeChannel
	}

	var sumL, sumR float64
	for i := range frames {
		base := i * channels
		l := float64(interleaved[base])
		r := float64(interleaved[base+1])
		sumL += l * l
		sumR += r * r
	}

	dbL := rmsSqToDB(sumL / float64(frames))
	dbR := rmsSqToDB(sumR / float64(frames))

	activeDB, altDB := dbL, dbR
	altCh := 1
	if c.activeChannel == 1 {
		activeDB, altDB = dbR, dbL
		altCh = 0
	}

	if altDB > autoSwitchFloorDB && altDB-activeDB > autoSwitchMarginDB {
		c.switchStreak++
		if c.switchStreak >= autoSwitchHoldHops {
			c.activeChannel = altCh
			c.switchStreak = 0
		}
	} else {
		c.switchStreak = 0
	}

	return c.activeChannel
}

func rmsSqToDB(meanSq float64) float64 {
	if meanSq <= autoSilenceRMSSqEps {
		return -100.0
	}

	return 10.0 * math.Log10(meanSq)
}
