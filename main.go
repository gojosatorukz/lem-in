package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	funcs "lemin/internals"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR: invalid input")
		return
	}

	filename := os.Args[1]

	if !strings.ContainsAny(filename, "/\\") {
		filename = filepath.Join("examples", filename)
	}

	fileContent, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("ERROR: no such file with " + filename + " name")
		return
	}

	fmt.Println(string(fileContent) + "\n")

	input := strings.Split(strings.ReplaceAll(strings.Trim(string(fileContent), "\n\r"), "\r\n", "\n"), "\n")

	numOfAnts, err := strconv.Atoi(input[0])
	if err != nil {
		fmt.Println("ERROR: invalid amount of ants")
		return
	}
	if numOfAnts < 1 {
		fmt.Println("ERROR: invalid amount of ants")
		return
	}

	rooms := make(map[string]funcs.Room)
	var roomNames []string
	skipNextLine := false
	var startRoomName string
	var endRoomName string

	for i := 1; i < len(input); i++ {
		if skipNextLine {
			skipNextLine = false
			continue
		}

		if input[i] == "" {
			continue
		}

		if len(input[i]) > 0 && input[i][0] == '#' {
			if input[i] == "##start" {
				if i+1 < len(input) {
					roomData := strings.Split(input[i+1], " ")
					if len(roomData) != 3 {
						fmt.Println("ERROR: invalid start room")
						return
					}
					startRoomName = roomData[0]
					rooms[roomData[0]] = funcs.Room{Name: startRoomName, Corx: roomData[1], Cory: roomData[2]}
					roomNames = append(roomNames, roomData[0])
					skipNextLine = true
				} else {
					fmt.Println("ERROR: invalid start comand")
					return
				}
				continue
			} else if input[i] == "##end" {
				if i+1 < len(input) {
					roomData := strings.Split(input[i+1], " ")
					if len(roomData) != 3 {
						fmt.Println("ERROR: invalid end room")
						return
					}
					endRoomName = roomData[0]
					rooms[roomData[0]] = funcs.Room{Name: endRoomName, Corx: roomData[1], Cory: roomData[2]}
					roomNames = append(roomNames, roomData[0])
					skipNextLine = true
				} else {
					fmt.Println("ERROR: invalid end comand")
					return
				}
				continue
			} else {
				continue
			}
		}

		roomData := strings.Split(input[i], " ")
		if len(roomData) == 3 {
			roomNames = append(roomNames, roomData[0])
			rooms[roomData[0]] = funcs.Room{Name: roomData[0], Corx: roomData[1], Cory: roomData[2]}
			continue
		}

		linkData := strings.Split(input[i], "-")
		if len(linkData) == 2 {
			if funcs.Contains(roomNames, linkData[0], linkData[1]) || linkData[0] == linkData[1] {
				fmt.Println("ERROR: invalid link data")
				return
			}

			room1 := rooms[linkData[0]]
			if !funcs.Contains(room1.Links, linkData[0], linkData[1]) {
				fmt.Println("ERROR: invalid link data2")
				return
			}

			room2 := rooms[linkData[1]]
			if !funcs.Contains(room2.Links, linkData[0], linkData[1]) {
				fmt.Println("ERROR: invalid link data3")
				return
			}

			room1.Links = append(room1.Links, linkData[1])
			room2.Links = append(room2.Links, linkData[0])
			rooms[linkData[0]] = room1
			rooms[linkData[1]] = room2
			continue
		}

		fmt.Println("ERROR: Invalid data in file" + filename)
		return
	}

	if startRoomName == "" || endRoomName == "" {
		fmt.Println("ERROR: no start or end room")
		return
	}

	startRoom := rooms[startRoomName]
	for _, link := range startRoom.Links {
		currentPath := []string{startRoomName}
		funcs.GetPaths(link, endRoomName, currentPath, rooms)
	}

	if len(funcs.PossPaths) == 0 {
		fmt.Println("ERROR: not any possible way")
		return
	} else if len(funcs.PossPaths) == 1 || numOfAnts == 1 {
		shortestLength := 1000000000
		shortestPath := []string{}
		for _, way := range funcs.PossPaths {
			if way[len(way)-1] != endRoomName {
				way = append(way, endRoomName)
			}
			if len(way) < shortestLength {
				shortestLength = len(way)
				shortestPath = way
			}
		}
		steps := shortestLength + numOfAnts - 1
		paths := [][]string{shortestPath}
		funcs.BestPath.Paths = paths
		funcs.BestPath.Steps = steps
	} else if len(funcs.PossPaths) > 1 && numOfAnts > 1 {
		funcs.BestPath.Steps = 10000000
		checkedCombinations := [][]int{}

		for k, path1 := range funcs.PossPaths {
			currentCombination := [][]string{path1}
			visitedNodes := []string{}
			currentCheck := []int{k}

			for j, path2 := range funcs.PossPaths {
				if k == j {
					continue
				}

				isValid := true
			outer:
				for _, str1 := range path1 {
					for _, str2 := range path2 {
						if str1 == str2 || !funcs.Contains(visitedNodes, str2, str2) {
							isValid = false
							break outer
						}
					}
				}

				if isValid {
					currentCombination = append(currentCombination, path2)
					visitedNodes = append(visitedNodes, path2...)
					currentCheck = append(currentCheck, j)
				}
			}

			if !funcs.MatchInt(checkedCombinations, currentCheck) {
				calculatedSteps, newCombination := funcs.CalcSteps(currentCombination, endRoomName, numOfAnts)
				if calculatedSteps < funcs.BestPath.Steps {
					funcs.BestPath.Paths = newCombination
					funcs.BestPath.Steps = calculatedSteps
				}

				checkedCombinations = append(checkedCombinations, currentCheck)
			}
		}
	}

	funcs.MakeOutput(numOfAnts)
}
