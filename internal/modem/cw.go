package modem

import (
	"bytes"
	"encoding/binary"
	"io"
	"strings"
)

var morseAlphabet = map[rune]string{
	'A': ".-", 'B': "-...", 'C': "-.-.", 'D': "-..", 'E': ".",
	'F': "..-.", 'G': "--.", 'H': "....", 'I': "..", 'J': ".---",
	'K': "-.-", 'L': ".-..", 'M': "--", 'N': "-.", 'O': "---",
	'P': ".--.", 'Q': "--.-", 'R': ".-.", 'S': "...", 'T': "-",
	'U': "..-", 'V': "...-", 'W': ".--", 'X': "-..-", 'Y': "-.--", 'Z': "--..",
	'0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-",
	'5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.",
	'/': "-..-.", '?': "..--..", '.': ".-.-.-", ',': "--..--",
}

// GenerateCW returns an io.Reader containing the 16-bit PCM audio stream of the morse code.
func GenerateCW(text string, wpm int, freq float64) io.Reader {
	buffer := new(bytes.Buffer)
	osc := NewOscillator(SampleRate) // 48000.0 from your modem constants

	ditMs := 1200.0 / float64(wpm)
	dahMs := 3.0 * ditMs
	spaceMs := ditMs
	charSpaceMs := 3.0 * ditMs
	wordSpaceMs := 7.0 * ditMs

	writeTone := func(durationMs float64) {
		samples := int((durationMs / 1000.0) * SampleRate)
		for i := 0; i < samples; i++ {
			sample := osc.NextSample(freq)
			binary.Write(buffer, binary.LittleEndian, sample)
		}
	}

	writeSilence := func(durationMs float64) {
		samples := int((durationMs / 1000.0) * SampleRate)
		for i := 0; i < samples; i++ {
			binary.Write(buffer, binary.LittleEndian, int16(0))
		}
	}

	text = strings.ToUpper(strings.TrimSpace(text))
	words := strings.Split(text, " ")

	for wIndex, word := range words {
		for cIndex, char := range word {
			code, exists := morseAlphabet[char]
			if !exists {
				continue
			}

			for sIndex, symbol := range code {
				if symbol == '.' {
					writeTone(ditMs)
				} else if symbol == '-' {
					writeTone(dahMs)
				}

				// Space between symbols of the same character
				if sIndex < len(code)-1 {
					writeSilence(spaceMs)
				}
			}

			// Space between characters of the same word
			if cIndex < len(word)-1 {
				writeSilence(charSpaceMs)
			}
		}

		// Space between words
		if wIndex < len(words)-1 {
			writeSilence(wordSpaceMs)
		}
	}

	return buffer
}
