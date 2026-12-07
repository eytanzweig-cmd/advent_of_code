package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Vector struct {
	x int
	y int
}

type LocNode struct {
	op        string
	vec       Vector
	location1 string
	location2 string
}

func resolve_location(LocName string, nodeList map[string][]LocNode, knownNodes map[string]Vector, from []string) (Vector, map[string]Vector, bool) {
	point, known := knownNodes[LocName]

	if known {
		return point, knownNodes, true
	}

	for i := range nodeList[LocName] {
		node := nodeList[LocName][i]
		if slices.Contains(from, node.location1) || slices.Contains(from, node.location2) {
			continue
		}
		from = append(from, LocName)
		switch node.op {
		case "b":

			point1, _, p1ok := resolve_location(node.location1, nodeList, knownNodes, from)
			point2, _, p2ok := resolve_location(node.location2, nodeList, knownNodes, from)
			if !p1ok || !p2ok {
				continue
			}
			meanx := (point1.x + point2.x) / 2
			meany := (point1.y + point2.y) / 2
			knownNodes[LocName] = Vector{x: meanx, y: meany}
			return Vector{x: meanx, y: meany}, knownNodes, true
		case "f":
			origin := Vector{0, 0}
			ok := false
			origin, _, ok = resolve_location(node.location1, nodeList, knownNodes, from)
			if !ok {
				continue
			}
			newx := origin.x + node.vec.x
			newy := origin.y + node.vec.y
			knownNodes[LocName] = Vector{x: newx, y: newy}
			return Vector{x: newx, y: newy}, knownNodes, true
		}
	}
	fmt.Println("Cannot resolve:", LocName)
	fmt.Println(LocName, ":", nodeList[LocName])
	return Vector{-1, -1}, knownNodes, false
}

func simplify_f(nodeList map[string][]LocNode, knownNodes map[string]Vector) (map[string]Vector, int) {
	count := 0
	for node_name, nodes := range nodeList {
		for i := range nodes {
			if nodes[i].op != "f" {
				continue
			}
			first_node, ok1 := knownNodes[node_name]
			second_node, ok2 := knownNodes[nodes[i].location1]
			if ok1 && !ok2 {
				coords := Vector{x: first_node.x - nodes[i].vec.x, y: first_node.y - nodes[i].vec.y}
				knownNodes[nodes[i].location1] = coords
				count++
			}
			if ok2 && !ok1 {
				coords := Vector{x: second_node.x + nodes[i].vec.x, y: second_node.y + nodes[i].vec.y}
				knownNodes[node_name] = coords
				count++
			}
		}
	}
	return knownNodes, count
}

func simplify_b(nodeList map[string][]LocNode, knownNodes map[string]Vector) (map[string]Vector, int) {
	count := 0
	for node_name, nodes := range nodeList {
		for i := range nodes {
			if nodes[i].op != "b" {
				continue
			}
			first_node, ok1 := knownNodes[node_name]
			second_node, ok2 := knownNodes[nodes[i].location1]
			third_node, ok3 := knownNodes[nodes[i].location2]
			if !ok1 && ok2 && ok3 {
				meanx := (third_node.x + second_node.x) / 2
				meany := (third_node.y + second_node.y) / 2
				knownNodes[node_name] = Vector{x: meanx, y: meany}
				count++
			}
			if ok1 && !ok2 && ok3 {
				deltax := (third_node.x - first_node.x)
				deltay := (third_node.y - first_node.y)
				knownNodes[nodes[i].location1] = Vector{x: first_node.x - deltax, y: first_node.y - deltay}
				count++
			}
			if ok1 && ok2 && !ok3 {
				deltax := (second_node.x - first_node.x)
				deltay := (second_node.y - first_node.y)
				knownNodes[nodes[i].location2] = Vector{x: first_node.x - deltax, y: first_node.y - deltay}
				count++
			}
		}
	}
	return knownNodes, count
}

func chain_f(nodeList map[string][]LocNode) (map[string][]LocNode, int) {
	count := 0
	for nodeA, nodes := range nodeList {
		for i := range nodes {
			if nodes[i].op != "f" {
				continue
			}
			nodeB := nodes[i].location1
			continuations := nodeList[nodeB]
			for j := range continuations {
				if continuations[j].op != "f" {
					continue
				}
				if continuations[j].location1 == nodeA {
					continue
				}
				new_x := nodes[i].vec.x + continuations[j].vec.x
				new_y := nodes[i].vec.y + continuations[j].vec.y

				coords := Vector{x: new_x, y: new_y}
				new_node := LocNode{op: continuations[j].op, location1: continuations[j].location1, vec: coords}
				if !slices.Contains(nodeList[nodeA], new_node) {
					nodeList[nodeA] = append(nodeList[nodeA], new_node)
					count += 1
				}
			}
		}
	}
	return nodeList, count
}


func clean_node_list(nodeList map[string][]LocNode, knownNodes map[string]Vector) map[string][]LocNode {
	// Clean anything already known
	for node, _ := range nodeList {
		_, already_known := knownNodes[node]
		if already_known {
			delete(nodeList, node)
		}
	}

	return nodeList
}

func main() {
	file, ferr := os.Open("./test.txt")
	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	// A map of all the connections
	locList := make(map[string][]LocNode, 0)
	knownNodes := make(map[string]Vector, 0)

	for scanner.Scan() {
		line := scanner.Text()
		split_line := strings.Split(line, " is ")

		node_name := split_line[0]

		operation := ""
		loc1 := ""
		loc2 := ""
		coords := Vector{0, 0}

		if strings.Contains(split_line[1], "at") {
			operation = "a"
			s, _ := strings.CutPrefix(split_line[1], "at ")
			s_split := strings.Split(s, ",")
			x, _ := strconv.Atoi(s_split[0])
			y, _ := strconv.Atoi(s_split[1])
			coords = Vector{x, y}
			knownNodes[node_name] = coords
			continue
		} else if strings.Contains(split_line[1], "between") {
			operation = "b"
			s, _ := strings.CutPrefix(split_line[1], "between ")
			s_split := strings.Split(s, " and ")
			loc1 = s_split[0]
			loc2 = s_split[1]
		} else {
			operation = "f"
			s_split := strings.Split(split_line[1], " from ")
			loc1 = s_split[1]
			s_split = strings.Split(s_split[0], ",")
			x, _ := strconv.Atoi(s_split[0])
			y, _ := strconv.Atoi(s_split[1])
			coords = Vector{x, y}
		}

		new_node := LocNode{op: operation, location1: loc1, location2: loc2, vec: coords}

		locList[node_name] = append(locList[node_name], new_node)
	}

	for k, v := range locList {
		for i := range v {
			operation := v[i].op
			if operation == "f" {
				new_x := v[i].vec.x * -1
				new_y := v[i].vec.y * -1
				coords := Vector{x: new_x, y: new_y}
				rev_node := LocNode{op: operation, location1: k, vec: coords}
				if !slices.Contains(locList[v[i].location1], rev_node) {
					locList[v[i].location1] = append(locList[v[i].location1], rev_node)
				}
			}
		}
	}

	total := 0
	count_b, count_f, count_c := 0,0,0
	for {
		locList, count_c = chain_f(locList)
		knownNodes, count_b = simplify_b(locList, knownNodes)
		knownNodes, count_f = simplify_f(locList, knownNodes)
		locList = clean_node_list(locList, knownNodes)
		total += count_b + count_f + count_c
		if count_b+count_f+count_c == 0 {
			break
		}
	}

//	shovel, knownNodes, _ := resolve_location("SHOVEL", locList, knownNodes, make([]string, 0))
//	fmt.Printf("Part 1: %d,%d\n", shovel.x, shovel.y)

	bigX, knownNodes, _ := resolve_location("X", locList, knownNodes, make([]string, 0))
	fmt.Printf("Part 2: %d,%d\n", bigX.x, bigX.y)

}
