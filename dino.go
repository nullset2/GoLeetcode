package main

import (
	"encoding/csv"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Stats struct {
	kind   string
	feet   float64
	stride float64
	maxAge int
}

func main() {
	dinos := make(map[string]*Stats)
	f1, _ := os.Open("dino1.csv")
	f2, _ := os.Open("dino2.csv")
	defer f1.Close()
	defer f2.Close()

	reader := csv.NewReader(f1)
	reader.Read()

	for {
		data, _ := reader.Read()
		if data == nil {
			break
		}
		f, _ := strconv.ParseFloat(strings.TrimSpace(data[2]), 64)
		dinos[strings.TrimSpace(data[0])] = &Stats{kind: strings.TrimSpace(data[1]), feet: f}
	}

	reader = csv.NewReader(f2)
	reader.Read()

	for {
		data, _ := reader.Read()
		if data == nil {
			break
		}
		name := strings.TrimSpace(data[0])
		f, _ := strconv.ParseFloat(strings.TrimSpace(data[1]), 64)
		a, _ := strconv.Atoi(strings.TrimSpace(data[2]))
		dinos[name].stride = f
		dinos[name].maxAge = a
	}

	speeds := make(map[float64]string, 0)
	for k, v := range dinos {
		legs := 0
		if v.kind == "bipedal" {
			legs = 2
		} else {
			legs = 4
		}
		speeds[((v.feet*v.stride)/float64(legs))*9.8] = k
	}

	keys := slices.Collect(maps.Keys(speeds))
	fmt.Println(keys)
	sort.Sort(sort.Reverse(sort.Float64Slice(keys)))
	fmt.Println(keys)
	for _, i := range keys {
		fmt.Println(speeds[i])
	}

	return
}
