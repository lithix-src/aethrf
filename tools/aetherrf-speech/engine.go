package main

import (
	"errors"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/v2/sherpa_onnx"
)

// voices are those of Kokoro, in the order of its file, and one that is quicker and plainer.
var voices = []voice{
	{"af", "American, a mix of Bella and Sarah"}, {"af_bella", "Bella, American"}, {"af_nicole", "Nicole, American, whispering"},
	{"af_sarah", "Sarah, American"}, {"af_sky", "Sky, American"}, {"am_adam", "Adam, American"}, {"am_michael", "Michael, American"},
	{"bf_emma", "Emma, British"}, {"bf_isabella", "Isabella, British"}, {"bm_george", "George, British"}, {"bm_lewis", "Lewis, British"},
	{quick, "Quick, for a slow computer"},
}

const quick = "quick"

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
		Lexicon: e.lexicon(), LengthScale: 1,
	}
	if e.mouth = e.load(c); e.mouth == nil {
		return nil, errors.New("the model that speaks could not be loaded")
	}
	return e, nil
}

const lexiconFile = "lexicon/lexicon-en-us.txt"

func (e *engine) lexicon() string { return e.models + "/" + lexiconFile }

func (e *engine) load(c sherpa.OfflineTtsConfig) *sherpa.OfflineTts {
	c.Model.NumThreads, c.MaxNumSentences = e.threads, 1
	return sherpa.NewOfflineTts(&c)
}

// hear returns the words. The model writes nothing at all if a voice begins after half a second of
// hiss, as over a radio whose speaker waits for a breath. So it gets the voice alone then.
func (e *engine) hear(s []float32) string {
	text := e.words(s)
	if text == "" {
		if voice := loudPart(s); len(voice) > 0 {
			text = e.words(voice)
		}
	}
	return text
}

func (e *engine) words(s []float32) string {
	stream := sherpa.NewOfflineStream(e.ear)
	defer sherpa.DeleteOfflineStream(stream)
	stream.AcceptWaveform(16000, level(s))
	e.ear.Decode(stream)
	return stream.GetResult().Text
}

func (e *engine) say(text, name string) ([]float32, int, error) {
	mouth, number := e.mouth, 0
	for i, v := range voices {
		if v.ID == name {
			number = i
		}
	}
	if name == quick {
		if e.quick == nil {
			var c sherpa.OfflineTtsConfig
			c.Model.Vits = sherpa.OfflineTtsVitsModelConfig{
				Model: e.models + "/ljspeech/en_US-ljspeech-medium.onnx", Tokens: e.models + "/ljspeech/tokens.txt", Lexicon: e.lexicon(),
				NoiseScale: 0.667, NoiseScaleW: 0.8, LengthScale: 1,
			}
			e.quick = e.load(c)
		}
		mouth, number = e.quick, 0
	}
	if mouth == nil {
		return nil, 0, errors.New("this voice could not be loaded")
	}
	sound := mouth.Generate(text, number, 1)
	if sound == nil || len(sound.Samples) == 0 {
		return nil, 0, errors.New("the voice made no sound")
	}
	return sound.Samples, sound.SampleRate, nil
}
