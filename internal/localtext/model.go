package localtext

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const Dimensions = 64
const modelRowBytes = Dimensions / 2

type Vector [Dimensions]float32

//go:embed model.gz
var modelData []byte

type embeddingModel struct {
	vocab   map[string]int
	scales  []byte
	weights []byte
}

var loadModel = sync.OnceValues(func() (*embeddingModel, error) {
	reader, err := gzip.NewReader(bytes.NewReader(modelData))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if len(data) < 8 {
		return nil, fmt.Errorf("incomplete local embedding model")
	}
	count := int(binary.LittleEndian.Uint32(data))
	vocabEnd := 8 + int(binary.LittleEndian.Uint32(data[4:]))
	scalesEnd := vocabEnd + 4*count
	if count <= 0 || vocabEnd > len(data) || scalesEnd+count*modelRowBytes != len(data) {
		return nil, fmt.Errorf("invalid local embedding model dimensions")
	}
	words := strings.Split(string(data[8:vocabEnd]), "\n")
	if len(words) != count {
		return nil, fmt.Errorf("invalid local embedding vocabulary")
	}
	vocab := make(map[string]int, count)
	for id, word := range words {
		vocab[word] = id
	}
	return &embeddingModel{vocab: vocab, scales: data[vocabEnd:scalesEnd], weights: data[scalesEnd:]}, nil
})

// Embed uses the released model's WordPiece vocabulary and mean pooling. Vector
// normalization makes the token count irrelevant to the pooled cosine score.
func Embed(text string) (Vector, error) {
	model, err := loadModel()
	if err != nil {
		return Vector{}, err
	}
	var vector Vector
	count := 0
	for _, word := range wordPieceWords(Limit(text, 3200)) {
		if count >= 320 {
			break
		}
		pieces := model.pieces(word)
		count += len(pieces)
		for _, id := range pieces {
			weights := model.weights[id*modelRowBytes : (id+1)*modelRowBytes]
			scale := math.Float32frombits(binary.LittleEndian.Uint32(model.scales[id*4:]))
			for i, weight := range weights {
				vector[2*i] += float32(int8(weight<<4)>>4) * scale
				vector[2*i+1] += float32(int8(weight)>>4) * scale
			}
		}
	}
	return vector.normalized(), nil
}

func wordPieceWords(text string) []string {
	var words []string
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	for _, r := range norm.NFD.String(strings.ToLower(text)) {
		switch {
		case unicode.Is(unicode.Mn, r) || r == '\uFFFD':
			continue
		case unicode.IsSpace(r):
			flush()
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			continue
		case unicode.Is(unicode.Han, r) || unicode.IsPunct(r) ||
			(r >= '!' && r <= '~' && !unicode.IsLetter(r) && !unicode.IsDigit(r)):
			flush()
			words = append(words, string(r))
		default:
			word.WriteRune(r)
		}
	}
	flush()
	return words
}

func (m *embeddingModel) pieces(word string) []int {
	if id, found := m.vocab[word]; found {
		return []int{id}
	}
	chars := []rune(word)
	if len(chars) > 100 {
		return nil
	}
	var result []int
	prefix := ""
	for start := 0; start < len(chars); {
		end := len(chars)
		for ; end > start; end-- {
			if id, found := m.vocab[prefix+string(chars[start:end])]; found {
				result = append(result, id)
				break
			}
		}
		if end == start {
			return nil
		}
		start = end
		prefix = "##"
	}
	return result
}

func (v Vector) Dot(other Vector) float32 {
	var sum float32
	for i, value := range v {
		sum += value * other[i]
	}
	return sum
}

func (v Vector) normalized() Vector {
	length := float32(math.Sqrt(float64(v.Dot(v))))
	if length > 0 {
		for i := range v {
			v[i] /= length
		}
	}
	return v
}

func Blend(title, body Vector) Vector {
	for i := range title {
		title[i] = 2*title[i] + body[i]
	}
	return title.normalized()
}

// Packed stores normalized document vectors as signed bytes for quick scoring.
func (v Vector) Packed() []byte {
	data := make([]byte, Dimensions)
	for i, value := range v {
		data[i] = byte(int8(math.Round(float64(value) * 127)))
	}
	return data
}

func (v Vector) Score(data []byte) float32 {
	if len(data) != Dimensions {
		return 0
	}
	var score float32
	for i, value := range data {
		score += v[i] * float32(int8(value))
	}
	return score / 127
}
