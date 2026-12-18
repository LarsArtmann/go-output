// Minimal DOM stub plus behavioural tests for graph.js, run with
// `node --test`. The stub and mount helper live in harness.mjs.
import assert from "node:assert/strict";
import { test } from "node:test";

const { mount, chain, loadInit, Document } = await import("./harness.mjs");
const initDAGGraph = loadInit();

test("long edges are routed through one dummy per skipped layer", () => {
	const dag = {
		nodes: [{ id: "a" }, { id: "m" }, { id: "c" }],
		edges: [
			{ from: "a", to: "m" },
			{ from: "m", to: "c" },
			{ from: "a", to: "c" },
		],
	};
	const view = mount(dag);
	const [shortEdge, , longEdge] = view.edges();
	assert.equal((shortEdge.querySelector("path").getAttribute("d").match(/ C /g) || []).length, 1);
	assert.equal((longEdge.querySelector("path").getAttribute("d").match(/ C /g) || []).length, 2);
});

test("a long edge bends around the node in the layer it crosses", () => {
	const dag = {
		nodes: [{ id: "a" }, { id: "m" }, { id: "c" }],
		edges: [
			{ from: "a", to: "m" },
			{ from: "m", to: "c" },
			{ from: "a", to: "c" },
		],
	};
	const view = mount(dag);
	const longEdge = view.edges()[2];
	const numbers = longEdge
		.querySelector("path")
		.getAttribute("d")
		.split(/[^-\d.e]+/)
		.filter(Boolean)
		.map(Number);
	// Sample the second bezier segment at its midpoint and check the curve stays
	// clear of m's box (m is 80 wide, 32 tall).
	const [mx, my] = view.centre(view.byId[1]);
	const bezier = (p0, p1, p2, p3, t) =>
		(1 - t) ** 3 * p0 + 3 * (1 - t) ** 2 * t * p1 + 3 * (1 - t) * t * t * p2 + t ** 3 * p3;
	const x = bezier(numbers[6], numbers[8], numbers[10], numbers[12], 0.5);
	const y = bezier(numbers[7], numbers[9], numbers[11], numbers[13], 0.5);
	const inside = x > mx && x < mx + 80 && y > my && y < my + 32;
	assert.equal(inside, false, `edge passes through m at (${x}, ${y}) vs box (${mx}, ${my})`);
});

test("barycenter ordering removes an avoidable crossing", () => {
	const dag = {
		nodes: [{ id: "a" }, { id: "b" }, { id: "x" }, { id: "y" }],
		edges: [
			{ from: "a", to: "y" },
			{ from: "b", to: "x" },
		],
	};
	const view = mount(dag);
	const [ax] = view.centre(view.byId[0]);
	const [bx] = view.centre(view.byId[1]);
	const [xx] = view.centre(view.byId[2]);
	const [yx] = view.centre(view.byId[3]);
	assert.equal(ax < bx, yx < xx, "y should sit under a and x under b");
});

test("marker ids are scoped to their container", () => {
	const first = mount(chain, undefined, "one");
	const second = mount(chain, undefined, "two");
	const ids = (view) => view.svg.querySelectorAll("marker").map((m) => m.getAttribute("id"));
	assert.deepEqual(ids(first), ["one-dag-arrow", "one-dag-arrow-hl"]);
	assert.deepEqual(ids(second), ["two-dag-arrow", "two-dag-arrow-hl"]);
	assert.ok(
		first.edges()[0].querySelector("path").getAttribute("marker-end").includes("#one-dag-arrow"),
	);
});

test("highlight keeps the whole upstream and downstream path", () => {
	const dag = {
		nodes: [{ id: "a" }, { id: "b" }, { id: "c" }, { id: "d" }],
		edges: [
			{ from: "a", to: "b" },
			{ from: "b", to: "c" },
			{ from: "a", to: "d" },
		],
	};
	const view = mount(dag);
	view.byId[1].fire("click");
	const dimmed = (id) => view.byId[id].classList.contains("dimmed");
	assert.deepEqual([0, 1, 2, 3].map(dimmed), [false, false, false, true]);
	assert.equal(view.byId[1].classList.contains("highlighted"), true);
	assert.equal(view.byId[1].getAttribute("aria-pressed"), "true");
	assert.deepEqual(
		view.edges().map((e) => e.classList.contains("highlighted")),
		[true, true, false],
	);

	view.byId[1].fire("click");
	assert.deepEqual([0, 1, 2, 3].map(dimmed), [false, false, false, false]);
	assert.equal(view.edges()[0].classList.contains("highlighted"), false);
});

test("clicking empty canvas clears the selection", () => {
	const view = mount(chain);
	view.byId[1].fire("click");
	view.svg.fire("click");
	assert.equal(view.byId[0].classList.contains("dimmed"), false);
});

test("nodes are keyboard operable buttons", () => {
	const view = mount(chain);
	assert.equal(view.byId[0].getAttribute("tabindex"), "0");
	assert.equal(view.byId[0].getAttribute("role"), "button");
	assert.equal(view.byId[0].getAttribute("aria-label"), "a", "defaults to the id when no tooltip");
	assert.equal(view.svg.getAttribute("role"), "group");

	view.byId[1].fire("keydown", { key: "Enter" });
	assert.equal(view.byId[0].classList.contains("dimmed"), false);
	view.byId[1].fire("keydown", { key: "Enter" });
	assert.equal(view.byId[0].classList.contains("dimmed"), false);

	view.byId[1].fire("keydown", { key: " " });
	assert.equal(view.byId[0].getAttribute("aria-pressed"), "false", "space acts on keyup");
	view.byId[1].fire("keyup", { key: " " });
	assert.equal(view.byId[1].getAttribute("aria-pressed"), "true");
	view.byId[1].fire("keyup", { key: " " });
	assert.equal(view.byId[1].getAttribute("aria-pressed"), "false");
});

test("decorative text is hidden from assistive technology", () => {
	const view = mount(chain, { showEdgeLabels: true });
	const labels = view.svg.querySelectorAll(".graph-layer-label");
	assert.ok(labels.length >= 2);
	for (const label of labels) assert.equal(label.getAttribute("aria-hidden"), "true");
});

test("label width counts code points, not UTF-16 units", () => {
	const view = mount({
		nodes: [
			{ id: "ascii", label: "12345678901" },
			{ id: "emoji", label: "12345📥67890" },
			{ id: "cjk", label: "12345中67890" },
		],
	});
	const width = (id) => Number(view.byId[id].querySelector("rect").getAttribute("width"));
	// All three labels have 11 code points. The emoji costs one wide glyph, not
	// the two narrow ones UTF-16 length would charge, and CJK counts double.
	assert.ok(width(1) - width(0) < 7, `emoji width ${width(1)} vs ascii ${width(0)}`);
	assert.ok(width(2) > width(0) + 3, `cjk width ${width(2)} vs ascii ${width(0)}`);
});

test("left-to-right layout advances along x", () => {
	const dag = {
		nodes: [
			{ id: "a", label: "A" },
			{ id: "b", label: "B" },
		],
		edges: [{ from: "a", to: "b" }],
	};
	const vertical = mount(dag);
	assert.ok(vertical.centre(vertical.byId[1])[1] > vertical.centre(vertical.byId[0])[1]);
	assert.equal(vertical.centre(vertical.byId[1])[0], vertical.centre(vertical.byId[0])[0]);

	const horizontal = mount(dag, { direction: "LR" }, "lr");
	assert.ok(horizontal.centre(horizontal.byId[1])[0] > horizontal.centre(horizontal.byId[0])[0]);
	assert.equal(horizontal.centre(horizontal.byId[1])[1], horizontal.centre(horizontal.byId[0])[1]);
	const [w, h] = horizontal.svg.getAttribute("viewBox").split(" ").map(Number).slice(2);
	assert.ok(w > h, "a deep graph is wider than tall in LR");
});

test("edge labels are drawn only on request", () => {
	const dag = {
		nodes: [{ id: "a" }, { id: "b" }],
		edges: [{ from: "a", to: "b", label: "founder" }],
	};
	assert.equal(mount(dag, undefined, "off").svg.querySelectorAll(".graph-edge-label").length, 0);
	const on = mount(dag, { showEdgeLabels: true }, "on");
	assert.equal(on.svg.querySelectorAll(".graph-edge-label")[0].textContent, "founder");
	assert.ok(on.edges()[0].querySelector("title"), "tooltip stays available");
});

test("unknown endpoints are dropped and duplicate edges collapse", () => {
	const dag = {
		nodes: [{ id: "a" }, { id: "b" }],
		edges: [
			{ from: "a", to: "b" },
			{ from: "a", to: "b" },
			{ from: "a", to: "ghost" },
		],
	};
	assert.equal(mount(dag).edges().length, 1);
});

test("cycles do not break the layout", () => {
	const dag = {
		nodes: [{ id: "p" }, { id: "q" }, { id: "r" }],
		edges: [
			{ from: "p", to: "q" },
			{ from: "q", to: "r" },
			{ from: "r", to: "p" },
		],
	};
	const view = mount(dag);
	assert.equal(view.nodes.length, 3);
	assert.equal(view.edges().length, 3);
});

test("mouse panning moves the viewBox and stays on the SVG", () => {
	const view = mount(chain);
	const before = view.svg.getAttribute("viewBox");
	view.svg.fire("pointerdown", { clientX: 100, clientY: 100 });
	view.svg.fire("pointermove", { clientX: 150, clientY: 100 });
	assert.notEqual(view.svg.getAttribute("viewBox"), before);
	assert.deepEqual(view.svg.captured, [1], "pointer is captured, not tracked on window");
});

test("malformed data shows an error panel instead of throwing", () => {
	const document = new Document();
	const container = document.register("bad");
	const data = document.register("bad-data", "script");
	data.textContent = "{not json";
	globalThis.document = document;
	initDAGGraph("bad", "bad-data");
	assert.match(container.innerHTML, /Invalid DAG data/);
});
