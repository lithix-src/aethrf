package main

import (
	"errors"
	"math"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/v2/sherpa_onnx"
)

type engine struct {
	models  string
	threads int
	ear     *sherpa.OfflineRecognizer
	mouth   *sherpa.OfflineTts
	quick   *sherpa.OfflineTts // Loaded when it is first used.
}

func open(models string, threads int) (*engine, error) {
	e := &engine{models: models, threads: threads}
	var ear sherpa.OfflineRecognizerConfig
	ear.FeatConfig = sherpa.FeatureConfig{SampleRate: 16000, FeatureDim: 80}
	ear.DecodingMethod = "greedy_search"
	ear.ModelConfig.Moonshine.Encoder = models + "/moonshine/encoder_model.ort"
	ear.ModelConfig.Moonshine.MergedDecoder = models + "/moonshine/decoder_model_merged.ort"
	ear.ModelConfig.Tokens = models + "/moonshine/tokens.txt"
	ear.ModelConfig.NumThreads = threads
	if e.ear = sherpa.NewOfflineRecognizer(&ear); e.ear == nil {
		return nil, errors.New("the model that hears could not be loaded")
	}
	var c sherpa.OfflineTtsConfig
	c.Model.Kokoro = sherpa.OfflineTtsKokoroModelConfig{
		Model: models + "/kokoro/model.onnx", Voices: models + "/kokoro/voices.bin", Tokens: models + "/kokoro/tokens.txt",
		Lexicon: models + "/" + words, LengthScale: 1,
	}
	if e.mouth = e.load(c); e.mouth == nil {
		return nil, errors.New("the model that speaks could not be loaded")
	}
	return e, nil
}

// The lists of the words that the voices can speak.
const (
	words      = "kokoro/lexicon-us-en.txt"
	quickWords = "lexicon/lexicon-en-us.txt"
)

func (e *engine) load(c sherpa.OfflineTtsConfig) *sherpa.OfflineTts {
	c.Model.NumThreads, c.MaxNumSentences = e.threads, 1
	return sherpa.NewOfflineTts(&c)
}

// hear returns the words. The model writes nothing at all if a voice begins after half a second of
// hiss, as over a radio whose speaker waits for a breath. So it gets the voice alone then.
func (e *engine) hear(s []float32) string {
	text := e.understand(s)
	if text == "" {
		if part := loudPart(s); len(part) > 0 {
			text = e.understand(part)
		}
	}
	return text
}

func (e *engine) understand(s []float32) string {
	stream := sherpa.NewOfflineStream(e.ear)
	defer sherpa.DeleteOfflineStream(stream)
	stream.AcceptWaveform(16000, level(s))
	e.ear.Decode(stream)
	return stream.GetResult().Text
}

// mostSpeed was measured with every kind of voice, whose sentences the station heard itself.
const mostSpeed = 1.3

// say speaks a text. A model has a speed and no pitch. So it speaks slower for a higher voice, and
// the sound then plays quicker, which brings the speed back. Spoken quicker than mostSpeed, words get
// lost, such as the 90 in 90.3, so a deep voice may be slower than what was asked for.
func (e *engine) say(text string, v voice, speed, pitch float64) ([]float32, int, error) {
	mouth := e.mouth
	if v.ID == quick {
		if e.quick == nil {
			var c sherpa.OfflineTtsConfig
			c.Model.Vits = sherpa.OfflineTtsVitsModelConfig{
				Model: e.models + "/ljspeech/en_US-ljspeech-medium.onnx", Tokens: e.models + "/ljspeech/tokens.txt", Lexicon: e.models + "/" + quickWords,
				NoiseScale: 0.667, NoiseScaleW: 0.8, LengthScale: 1,
			}
			e.quick = e.load(c)
		}
		mouth = e.quick
	}
	if mouth == nil {
		return nil, 0, errors.New("this voice could not be loaded")
	}
	sound := mouth.Generate(text, v.number, float32(min(speed/pitch, mostSpeed)))
	if sound == nil || len(sound.Samples) == 0 {
		return nil, 0, errors.New("the voice made no sound")
	}
	return sound.Samples, int(math.Round(float64(sound.SampleRate) * pitch)), nil
}
