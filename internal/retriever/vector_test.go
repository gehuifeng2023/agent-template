package retriever
import "testing"
func TestCosineIdenticalVectors(t *testing.T){if got:=Cosine([]float64{1,0},[]float64{1,0});got!=1{t.Fatalf("got %v",got)}}
