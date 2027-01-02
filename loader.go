package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/irevle/loghertz/internal/audiofile"
	"github.com/ncruces/zenity"
)

const playbackRate = 48000

type song struct {
	name  string
	audio *audiofile.Audio
	pcm   []byte
}

type loadResult struct {
	song *song
	err  error
}

// decodes file in bg
func load(name string, read func() ([]byte, error)) <-chan loadResult {
	done := make(chan loadResult, 1)
	go func() {
		data, err := read()
		if err != nil {
			done <- loadResult{err: err}
			return
		}
		decoded, err := audiofile.Decode(data)
		if err != nil {
			done <- loadResult{err: err}
			return
		}
		done <- loadResult{song: &song{name: displayName(name), audio: decoded, pcm: interleave(decoded)}}
	}()
	return done
}

func loadPath(path string) (string, <-chan loadResult) {
	name := filepath.Base(path)
	return name, load(name, func() ([]byte, error) { return os.ReadFile(path) })
}

func loadDropped(files fs.FS) (string, <-chan loadResult, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return "", nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		return name, load(name, func() ([]byte, error) { return fs.ReadFile(files, name) }), nil
	}
	return "", nil, errors.New("drop a song, not a folder")
}

// packs the samles as left, right, left, right for player
func interleave(a *audiofile.Audio) []byte {
	pcm := make([]byte, 0, len(a.Left)*8)
	for i := range a.Left {
		pcm = binary.LittleEndian.AppendUint32(pcm, math.Float32bits(a.Left[i]))
		pcm = binary.LittleEndian.AppendUint32(pcm, math.Float32bits(a.Right[i]))
	}
	return pcm
}

func (s *song) newPlayer(context *audio.Context) (*audio.Player, error) {
	source := audio.ResampleReaderF32(bytes.NewReader(s.pcm), int64(len(s.pcm)), s.audio.SampleRate, playbackRate)
	return context.NewPlayerF32(source)
}

// pickResult is the file chosen in the open dialog. The path is empty if the
// dialog was canceled
type pickResult struct {
	path string
	err  error
}

// pickFile shows the system's open dialog in the background, so the song
// keeps playing while you look around
func pickFile() <-chan pickResult {
	done := make(chan pickResult, 1)
	go func() {
		path, err := zenity.SelectFile(
			zenity.Title("Open a song"),
			zenity.FileFilter{
				Name:     "Songs (WAV, FLAC, MP3)",
				Patterns: []string{"*.wav", "*.flac", "*.mp3"},
				CaseFold: true,
			},
		)
		if errors.Is(err, zenity.ErrCanceled) {
			err = nil
		}
		done <- pickResult{path: path, err: err}

	}()
	return done
}

// pick shows the open dialog, unless it is already open
func (a *App) pick() error {
	if a.picking == nil {
		a.picking = pickFile()
	}
	return nil
}

// updatePicking picks up the file chosen in the open dialog
func (a *App) updatePicking() {
	select {
	case result := <-a.picking:
		a.picking = nil
		if result.err != nil {
			a.show("Could not show the open dialog: " + result.err.Error())
		} else if result.path != "" {
			a.open(result.path)
		}
	default:
		// The dialog is still open, or was never opened.
	}
}

func (a *App) open(path string) {
	name, loading := loadPath(path)
	a.loading = loading
	a.message = "Loading " + displayName(name) + "..."
}

// updateLoading starts loading dropped files and picks up finished ones
func (a *App) updateLoading() {
	if files := ebiten.DroppedFiles(); files != nil {
		name, loading, err := loadDropped(files)
		if err != nil {
			a.show(err.Error())
		} else {
			a.loading = loading
			a.message = "Loading " + displayName(name) + "..."
		}
	}

	select {
	case result := <-a.loading:
		a.loading = nil
		a.message = ""
		err := result.err
		if err == nil {
			err = a.play(result.song)
		}
		if err != nil {
			a.show("Could not open it: " + err.Error())
		}
	default:
		// Still loading, or nothing to load
	}
}
