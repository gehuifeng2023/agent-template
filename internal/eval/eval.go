package eval

import (
	"agent-template/internal/model"
	"strings"
)

type Evaluator interface {
	Evaluate(string, []model.Source) model.Quality
}
type Simple struct{}

func (Simple) Evaluate(answer string, sources []model.Source) model.Quality {
	q := model.Quality{HasSources: len(sources) > 0, Score: .5}
	if q.HasSources {
		q.Score += .3
	} else {
		q.Warnings = append(q.Warnings, "没有引用来源")
	}
	if strings.Contains(answer, "无法确定") {
		q.Score += .1
	}
	if len([]rune(answer)) < 20 {
		q.Score -= .2
		q.Warnings = append(q.Warnings, "回答过短")
	}
	if q.Score < 0 {
		q.Score = 0
	}
	if q.Score > 1 {
		q.Score = 1
	}
	return q
}
