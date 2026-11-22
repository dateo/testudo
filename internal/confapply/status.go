package confapply

import (
	"bytes"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// KindReader is a stage that says which kinds of the model its Render
// reads (ADR 0013). The engine reports a kind as applied, pending or
// failed by the stages that read it.
type KindReader interface {
	Kinds() []model.Kind
}

// StageFailure is why a stage does not run what the model says.
type StageFailure struct {
	Phase string    `json:"phase"`
	Error string    `json:"error"`
	At    time.Time `json:"at"`
}

// StageStatus is what one stage runs compared with the model.
type StageStatus struct {
	Kinds []model.Kind `json:"kinds,omitempty"`
	// Applied: the stage has applied the model since the start.
	Applied bool `json:"applied"`
	// InSync: what the stage last applied is what the current model
	// renders to.
	InSync  bool          `json:"in_sync"`
	Failure *StageFailure `json:"failure,omitempty"`
}

// stageFailed notes a stage's failure and returns the error.
func (e *Engine) stageFailed(se *StageError) *StageError {
	if e.stageErr == nil {
		e.stageErr = map[string]StageFailure{}
	}
	e.stageErr[se.Stage] = StageFailure{Phase: se.Phase, Error: se.Err.Error(), At: time.Now().UTC()}
	return se
}

// Status reports, per stage, the kinds it reads and whether it runs what
// the current model renders to.
func (e *Engine) Status() map[string]StageStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	arts, rerr := e.render(e.store.Current())
	out := make(map[string]StageStatus, len(e.stages))
	for _, st := range e.stages {
		ss := StageStatus{}
		if kr, ok := st.(KindReader); ok {
			ss.Kinds = kr.Kinds()
		}
		if f, ok := e.stageErr[st.Name()]; ok {
			ss.Failure = &f
		}
		if last, ok := e.appliedArt[st.Name()]; ok {
			ss.Applied = true
			ss.InSync = rerr == nil && bytes.Equal(last, arts[st.Name()])
		}
		out[st.Name()] = ss
	}
	return out
}
