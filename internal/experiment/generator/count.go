package generator

import "math/big"

// ScenarioCounts returns exact manifest-row counts indexed by mutation count.
// Index zero follows WalkCombinations' convention of producing no scenarios.
// Counts depend on the registry, not the seed (which must support all operators).
func ScenarioCounts() []*big.Int {
	return combinationCounts(operators, incompatibilities)
}

func combinationCounts(groups [][]MutationOperator, policy IncompatibilityPolicy) []*big.Int {
	conflicts, groupCount := operatorConflictSets(groups, policy)
	graph := compressEquivalentOperators(conflicts)
	counter := combinationCounter{graph: graph, memo: make(map[string][]*big.Int)}
	polynomial := counter.count(graph.allVertices())

	// Internally the empty subset contributes one to the recurrence, but the
	// generator emits no scenarios for mutation count zero.
	counts := zeroPolynomial(groupCount + 1)
	for size := 1; size < len(polynomial); size++ {
		counts[size].Set(polynomial[size])
	}
	return counts
}

// Each bit set contains the operator itself and every operator it conflicts
// with. Operators from the same group always conflict.
func operatorConflictSets(groups [][]MutationOperator, policy IncompatibilityPolicy) ([]big.Int, int) {
	var operators []MutationOperator
	var groupIDs []int
	groupCount := 0
	for _, group := range groups {
		if len(group) == 0 {
			continue
		}
		for _, operator := range group {
			operators = append(operators, operator)
			groupIDs = append(groupIDs, groupCount)
		}
		groupCount++
	}

	conflicts := make([]big.Int, len(operators))
	for i, operator := range operators {
		for j, other := range operators {
			if groupIDs[i] == groupIDs[j] || conflictsWithCurrent(operator, []MutationOperator{other}, policy) {
				conflicts[i].SetBit(&conflicts[i], j, 1)
			}
		}
	}
	return conflicts, groupCount
}

// A vertex represents interchangeable operators. Its weight is the number of
// alternatives; its conflict set includes itself so inclusion removes it too.
type weightedConflictGraph struct {
	conflicts []big.Int
	weights   []int64
}

// Identical conflict sets mean operators conflict with each other and with
// exactly the same other operators. Replace them with one weighted vertex.
func compressEquivalentOperators(conflicts []big.Int) weightedConflictGraph {
	var representatives []int
	var weights []int64
	classes := make(map[string]int)
	for operator := range conflicts {
		key := string(conflicts[operator].Bytes())
		if class, exists := classes[key]; exists {
			weights[class]++
		} else {
			classes[key] = len(representatives)
			representatives = append(representatives, operator)
			weights = append(weights, 1)
		}
	}

	graph := weightedConflictGraph{
		conflicts: make([]big.Int, len(representatives)),
		weights:   weights,
	}
	for vertex, operator := range representatives {
		for otherVertex, otherOperator := range representatives {
			if conflicts[operator].Bit(otherOperator) != 0 {
				graph.conflicts[vertex].SetBit(&graph.conflicts[vertex], otherVertex, 1)
			}
		}
	}
	return graph
}

func (graph weightedConflictGraph) allVertices() *big.Int {
	vertices := new(big.Int)
	for vertex := range graph.conflicts {
		vertices.SetBit(vertices, vertex, 1)
	}
	return vertices
}

type combinationCounter struct {
	graph weightedConflictGraph
	// Memoized polynomials are immutable: coefficient k counts size-k subsets.
	memo map[string][]*big.Int
}

func (counter *combinationCounter) count(vertices *big.Int) []*big.Int {
	if vertices.Sign() == 0 {
		return []*big.Int{big.NewInt(1)}
	}
	key := string(vertices.Bytes())
	if result, exists := counter.memo[key]; exists {
		return result
	}

	component, branchVertex := counter.graph.componentAndBranchVertex(vertices)
	remainder := new(big.Int).AndNot(vertices, component)
	var result []*big.Int
	if remainder.Sign() != 0 {
		// Disconnected components can be selected independently.
		result = multiplyPolynomials(counter.count(component), counter.count(remainder))
	} else {
		result = counter.countIncludingOrExcluding(vertices, branchVertex)
	}
	counter.memo[key] = result
	return result
}

func (counter *combinationCounter) countIncludingOrExcluding(vertices *big.Int, vertex int) []*big.Int {
	withoutVertex := new(big.Int).Set(vertices)
	withoutVertex.SetBit(withoutVertex, vertex, 0)
	withoutConflicts := new(big.Int).AndNot(vertices, &counter.graph.conflicts[vertex])
	excluded := counter.count(withoutVertex)
	included := counter.count(withoutConflicts)

	// P(G) = P(G without vertex) + weight * x * P(G without its conflicts).
	// Including the vertex adds one mutation and selects one of its alternatives.
	result := zeroPolynomial(max(len(excluded), len(included)+1))
	for size, count := range excluded {
		result[size].Set(count)
	}
	weight := big.NewInt(counter.graph.weights[vertex])
	for size, count := range included {
		var weightedCount big.Int
		weightedCount.Mul(count, weight)
		result[size+1].Add(result[size+1], &weightedCount)
	}
	return result
}

// Traverse one connected component and choose its highest-degree vertex for
// branching. Removing many conflicts at once reduces the recursive search.
// vertices must be nonempty.
func (graph weightedConflictGraph) componentAndBranchVertex(vertices *big.Int) (*big.Int, int) {
	first := int(vertices.TrailingZeroBits())
	component := new(big.Int)
	component.SetBit(component, first, 1)
	queue := []int{first}
	branchVertex, highestDegree := first, -1
	for len(queue) > 0 {
		vertex := queue[0]
		queue = queue[1:]
		adjacent := new(big.Int).And(&graph.conflicts[vertex], vertices)
		degree := bitCount(adjacent)
		if degree > highestDegree {
			branchVertex, highestDegree = vertex, degree
		}
		unseen := new(big.Int).AndNot(adjacent, component)
		for next := 0; next < unseen.BitLen(); next++ {
			if unseen.Bit(next) != 0 {
				queue = append(queue, next)
			}
		}
		component.Or(component, unseen)
	}
	return component, branchVertex
}

func bitCount(set *big.Int) int {
	count := 0
	for bit := 0; bit < set.BitLen(); bit++ {
		count += int(set.Bit(bit))
	}
	return count
}

func multiplyPolynomials(left, right []*big.Int) []*big.Int {
	result := zeroPolynomial(len(left) + len(right) - 1)
	for leftSize, leftCount := range left {
		for rightSize, rightCount := range right {
			var product big.Int
			product.Mul(leftCount, rightCount)
			size := leftSize + rightSize
			result[size].Add(result[size], &product)
		}
	}
	return result
}

func zeroPolynomial(size int) []*big.Int {
	result := make([]*big.Int, size)
	for i := range result {
		result[i] = new(big.Int)
	}
	return result
}
