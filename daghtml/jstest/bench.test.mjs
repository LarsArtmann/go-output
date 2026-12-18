// Layout-scaling bench for graph.js: renders synthetic graphs of growing
// size and reports wall-clock layout time plus the crossing count. The
// barycenter pass count adapts to graph size (see graph.js); this suite
// pins that the 1,000-node render stays inside a sane budget and keeps
// the reported timings visible in CI logs.
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { test } from "node:test";
import assert from "node:assert/strict";

const { loadInit, Document } = await import("./harness.mjs");
const initDAGGraph = loadInit();

function syntheticDag(layers, perLayer) {
	const nodes = [];
	const edges = [];
	let id = 0;
	const ids = [];
	for (let r = 0; r < layers; r++) {
		const row = [];
		for (let i = 0; i < perLayer; i++) {
			const name = "n" + id++;
			row.push(name);
			nodes.push({ id: name, label: name, color: "#4a90d9" });
		}
		if (r > 0) {
			for (let i = 0; i < perLayer; i++) {
				edges.push({ from: row[i], to: ids[r - 1][i % perLayer] });
			}
		}
		ids.push(row);
	}
	return { nodes, edges };
}

test("1,000-node layout completes inside the budget", (t) => {
	const dag = syntheticDag(10, 100);
	assert(dag.nodes.length === 1000, "the synthetic graph has 1,000 nodes");
	assert(dag.edges.length === 900);

	const document = new Document();
	const container = document.register("bench");
	const data = document.register("bench-data", "script");
	data.textContent = JSON.stringify(dag);
	globalThis.document = document;

	const started = performance.now();
	initDAGGraph("bench", "bench-data", {});
	const elapsed = performance.now() - started;

	const svg = container.children.find((c) => c.tag === "svg");
	const nodeCount = svg.querySelectorAll(".graph-node").length;
	assert.equal(nodeCount, 1000, "every node rendered");

	// Generous budget (the suite must never flake on a loaded runner);
	// the *reported* number is what we track across releases.
	console.log(`1,000-node layout: ${elapsed.toFixed(0)}ms`);
	assert.ok(elapsed < 5000, `layout took ${elapsed.toFixed(0)}ms, budget is 5000ms`);
});

