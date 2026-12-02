// Package audio records the microphone to a 16 kHz mono WAV file using
// whichever capture tool the OS already has (arecord, sox, ffmpeg,
// afrecord), and validates the WAV files whisper.cpp is asked to read.
package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// WAVInfo describes a PCM WAV file well enough to gate transcription.
type WAVInfo struct {
	Channels   int
	SampleRate int
	Bits       int
	DataBytes  int
	Duration   float64 // seconds, approximate
}

// ErrNotWAV means the file is not a PCM RIFF/WAVE file.
var ErrNotWAV = errors.New("not a PCM WAV file")

// InspectWAV parses the RIFF header of a PCM WAV file.
func InspectWAV(path string) (WAVInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return WAVInfo{}, err
	}
	defer f.Close()
	return ReadWAVHeader(f)
}

// ReadWAVHeader parses a RIFF/WAVE header from r, scanning chunks until
// it finds fmt and data.
func ReadWAVHeader(r io.Reader) (WAVInfo, error) {
	var riff [12]byte
	if _, err := io.ReadFull(r, riff[:]); err != nil {
		return WAVInfo{}, ErrNotWAV
	}
	if string(riff[0:4]) != "RIFF" || string(riff[8:12]) != "WAVE" {
		return WAVInfo{}, ErrNotWAV
	}
	var w WAVInfo
	gotFmt, gotData := false, false
	var chunk [8]byte
	for {
		if _, err := io.ReadFull(r, chunk[:]); err != nil {
			break
		}
		size := int(binary.LittleEndian.Uint32(chunk[4:8]))
		switch string(chunk[0:4]) {
		case "fmt ":
			buf := make([]byte, size)
			if _, err := io.ReadFull(r, buf); err != nil {
				return WAVInfo{}, ErrNotWAV
			}
			if size < 16 || binary.LittleEndian.Uint16(buf[0:2]) != 1 {
				return WAVInfo{}, fmt.Errorf("unsupported WAV encoding (need PCM)")
			}
			w.Channels = int(binary.LittleEndian.Uint16(buf[2:4]))
			w.SampleRate = int(binary.LittleEndian.Uint32(buf[4:8]))
			w.Bits = int(binary.LittleEndian.Uint16(buf[14:16]))
			gotFmt = true
		case "data":
			w.DataBytes = size
			gotData = true
			if _, err := io.CopyN(io.Discard, r, int64(size)); err != nil {
				// truncated data chunk: still report what the header said
			}
		default:
			io.CopyN(io.Discard, r, int64(size))
		}
		if size%2 == 1 {
			io.CopyN(io.Discard, r, 1) // chunks are word-aligned
		}
	}
	if !gotFmt || !gotData {
		return WAVInfo{}, ErrNotWAV
	}
	bytesPerSec := w.SampleRate * w.Channels * w.Bits / 8
	if bytesPerSec > 0 {
		w.Duration = float64(w.DataBytes) / float64(bytesPerSec)
	}
	return w, nil
}

// WriteWAV writes raw signed 16-bit little-endian PCM samples as a
// mono WAV file at the given sample rate. Used by recorders that emit
// raw PCM and by tests.
func WriteWAV(path string, samples []int16, sampleRate int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data := int32(len(samples) * 2)
	hdr := make([]byte, 44)
	copy(hdr[0:4], "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(36+data))
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(hdr[22:24], 1) // mono
	binary.LittleEndian.PutUint32(hdr[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(hdr[28:32], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(hdr[32:34], 2) // block align
	binary.LittleEndian.PutUint16(hdr[34:36], 16)
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], uint32(data))
	if _, err := f.Write(hdr); err != nil {
		return err
	}
	buf := make([]byte, 2)
	for _, s := range samples {
		binary.LittleEndian.PutUint16(buf, uint16(s))
		if _, err := f.Write(buf); err != nil {
			return err
		}
	}
	return nil
}
