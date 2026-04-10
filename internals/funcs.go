package funcs

import (
	"fmt"
	"sort"
	"strings"
)

type Room struct {
	Name  string
	Corx  string
	Cory  string
	Links []string
}

var BestPath struct {
	Steps int
	Paths [][]string
}

var PossPaths [][]string

func Contains(slice []string, key1, key2 string) bool {
	for _, word := range slice {
		if key1 == word || key2 == word {
			return false
		}
	}
	return true
}

func GetPaths(name, key string, currentPath []string, rooms map[string]Room) {
	currentPath = append(currentPath, name)

	if name == key {
		slice := make([]string, len(currentPath)-1)
		copy(slice, currentPath[1:len(currentPath)-1])

		for i := len(slice) - 1; i >= 0; i-- {
			if slice[i] == "" {
				slice = append(slice[:i], slice[i+1:]...)
			} else {
				break
			}
		}

		if len(PossPaths) > 0 {
			for i := len(PossPaths) - 1; i > 0; i-- {
				if len(slice) != 0 {
					if len(PossPaths[i]) > len(slice) {
						if HasPrefixSlice(PossPaths[i], slice) {
							PossPaths = append(PossPaths[:i], PossPaths[i+1:]...)
						}
					} else {
						if HasPrefixSlice(slice, PossPaths[i]) {
							return
						}
					}
				}
			}
		}

		if len(slice) == 0 {
			slice = append(slice, key)
		}
		PossPaths = append(PossPaths, slice)
		return
	}

	room := rooms[name]
	for _, link := range room.Links {
		if !Contains(currentPath, link, link) {
			continue
		}
		if link != name {
			GetPaths(link, key, currentPath, rooms)
		}
	}
}

func HasPrefixSlice(big, prefix []string) bool {
	if len(big) < len(prefix) {
		return false
	}
	for i := range prefix {
		if big[i] != prefix[i] {
			return false
		}
	}
	return true
}

func MatchInt(slice [][]int, key []int) bool {
	counter := 0
	for _, s := range slice {
		if len(s) == len(key) {
			sort.Ints(s)
			sort.Ints(key)
			for i := 0; i < len(s); i++ {
				if s[i] == key[i] {
					counter++
				}
			}
			if len(s) == counter {
				return true
			}
		}
	}
	return false
}

func CalcSteps(paths [][]string, end string, amountAnts int) (int, [][]string) {
	var active int
	maxLen := 0
	steps := 0
	diff := 0
	pathsWithEnd := [][]string{}

	for _, path := range paths {
		if path[len(path)-1] != end {
			path = append(path, end)
		}
		if len(path) > maxLen {
			maxLen = len(path)
		}
		pathsWithEnd = append(pathsWithEnd, path)
	}

	if maxLen != 0 {
		for _, path := range pathsWithEnd {
			if len(path) < maxLen {
				diff += maxLen - len(path)
			}
		}
	}

	active += len(paths) + diff
	if amountAnts >= active {
		steps = (amountAnts-diff)/len(paths) + maxLen - 1
		extra := (amountAnts - diff) % len(paths)
		if extra != 0 {
			steps += 1
		}
	} else {
		sort.Slice(paths, func(i, j int) bool {
			return len(paths[i]) < len(paths[j])
		})
		paths = paths[:len(paths)-1]
		steps, pathsWithEnd = CalcSteps(paths, end, amountAnts)
	}

	sort.Slice(pathsWithEnd, func(i, j int) bool {
		return len(pathsWithEnd[i]) < len(pathsWithEnd[j])
	})
	return steps, pathsWithEnd
}

func MakeOutput(numOfAnts int) {
	paths := BestPath.Paths

	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	n := len(paths)
	assigned := make([]int, n)

	for ant := 1; ant <= numOfAnts; ant++ {
		bestPathIdx := 0
		minTime := len(paths[0]) + assigned[0]
		for i := 1; i < n; i++ {
			time := len(paths[i]) + assigned[i]
			if time < minTime {
				minTime = time
				bestPathIdx = i
			}
		}
		assigned[bestPathIdx]++
	}

	type antInfo struct {
		id        int
		pathIdx   int
		posInPath int
	}

	var activeAnts []*antInfo
	nextAntID := 1
	antsFinished := 0

	for antsFinished < numOfAnts {
		var moves []string

		for _, ant := range activeAnts {
			if ant.posInPath < len(paths[ant.pathIdx])-1 {
				ant.posInPath++
				moves = append(moves, fmt.Sprintf("L%d-%s", ant.id, paths[ant.pathIdx][ant.posInPath]))

				if ant.posInPath == len(paths[ant.pathIdx])-1 {
					antsFinished++
				}
			}
		}

		for i := 0; i < n; i++ {
			if assigned[i] > 0 && nextAntID <= numOfAnts {

				newAnt := &antInfo{
					id:        nextAntID,
					pathIdx:   i,
					posInPath: 0,
				}
				activeAnts = append(activeAnts, newAnt)
				moves = append(moves, fmt.Sprintf("L%d-%s", newAnt.id, paths[i][0]))

				if len(paths[i]) == 1 {
					antsFinished++
				}

				assigned[i]--
				nextAntID++
			} else {

				continue
			}
		}

		if len(moves) > 0 {

			sort.Slice(moves, func(i, j int) bool {
				var idI, idJ int
				fmt.Sscanf(moves[i], "L%d", &idI)
				fmt.Sscanf(moves[j], "L%d", &idJ)
				return idI < idJ
			})
			fmt.Println(strings.Join(moves, " "))
		}
	}
}
