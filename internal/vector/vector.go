package vector 

type Vector struct {
	Values []float64
	Metadata map[string]string
}

type Collection struct {
	Name string 
	dim int
	Vectors map[string]*Vector
}
