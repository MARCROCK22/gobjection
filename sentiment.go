package main

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// Sentiment is how whoever says a text seems to feel.
type Sentiment int

// They are in the order in which the model scores them.
const (
	Negative Sentiment = iota
	Neutral
	Positive

	sentimentCount = iota
)

// SentimentModel guesses the sentiment of texts in many languages. It is
// "twitter-xlm-roberta-base-sentiment", the same one that objection_engine uses.
type SentimentModel struct {
	tokenizer *Tokenizer
	network   *Network
}

// sentimentModel returns the model, which has to be downloaded before.
var sentimentModel = sync.OnceValue(func() *SentimentModel {
	model, err := loadSentimentModel()
	if errors.Is(err, fs.ErrNotExist) {
		log.Panicf("auto_pose needs a model. Download it by running this program with -download-model (%v)", err)
	}
	if err != nil {
		log.Panicf("failed to load the model of the sentiments: %v", err)
	}
	return model
})

func loadSentimentModel() (*SentimentModel, error) {
	tokenizer, err := loadTokenizer(tokenizerPath)
	if err != nil {
		return nil, err
	}
	model, err := os.ReadFile(networkPath)
	if err != nil {
		return nil, err
	}

	// The system may have another copy, which is used if the path is not absolute.
	path, err := filepath.Abs(libraryPath())
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	api, err := loadONNX(path)
	if err != nil {
		return nil, err
	}
	network, err := newNetwork(api, model)
	if err != nil {
		return nil, err
	}
	return &SentimentModel{tokenizer: tokenizer, network: network}, nil
}

func (m *SentimentModel) sentimentOf(text string) Sentiment {
	scores, err := m.scores(text)
	if err != nil {
		log.Panicf("failed to guess the sentiment of %q: %v", text, err)
	}
	best := Negative
	for sentiment, score := range scores {
		if score > scores[best] {
			best = Sentiment(sentiment)
		}
	}
	return best
}

// scores returns how much a text matches each sentiment.
func (m *SentimentModel) scores(text string) ([]float32, error) {
	ids := m.tokenizer.encode(text)
	mask := make([]int64, len(ids)) // which ones have to be read: all of them
	for i := range mask {
		mask[i] = 1
	}
	scores := make([]float32, sentimentCount)
	err := m.network.run(map[string][]int64{"input_ids": ids, "attention_mask": mask}, "logits", scores)
	return scores, err
}
