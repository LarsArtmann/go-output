import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

// Shared DOM stub + mount helper for the daghtml JS test suites. The
// production code is loaded as-is and driven through the same calls the
// generated HTML makes.
export function loadInit() {
	const graphJS = readFileSync(fileURLToPath(new URL("../graph.js", import.meta.url)), "utf8");
	globalThis.initDAGGraph = new Function(graphJS + "\nreturn initDAGGraph;")();
	return globalThis.initDAGGraph;
}

class ClassList {
	constructor() {
		this.set = new Set();
	}
	add(...names) {
		names.forEach((n) => this.set.add(n));
	}
	remove(...names) {
		names.forEach((n) => this.set.delete(n));
	}
	toggle(name, force) {
		const on = force === undefined ? !this.set.has(name) : force;
		if (on) this.set.add(name);
		else this.set.delete(name);
		return on;
	}
	contains(name) {
		return this.set.has(name);
	}
}

class Element {
	constructor(tag, namespace) {
		this.tag = tag;
		this.namespace = namespace;
		this.attrs = {};
		this.children = [];
		this.dataset = {};
		this.style = {};
		this.classList = new ClassList();
		this.listeners = {};
		this.parentNode = null;
		this.textContent = "";
		this.captured = [];
	}
	setAttribute(name, value) {
		this.attrs[name] = String(value);
	}
	getAttribute(name) {
		return this.attrs[name];
	}
	appendChild(child) {
		child.parentNode = this;
		this.children.push(child);
		return child;
	}
	set innerHTML(value) {
		this._html = (this._html || "") + value;
	}
	get innerHTML() {
		return this._html || "";
	}
	addEventListener(type, fn) {
		(this.listeners[type] ||= []).push(fn);
	}
	fire(type, overrides = {}) {
		const target = overrides.target || this;
		const event = {
			target,
			key: "",
			clientX: 0,
			clientY: 0,
			pointerId: 1,
			pointerType: "mouse",
			button: 0,
			touches: [],
			prevented: false,
			preventDefault() {
				this.prevented = true;
			},
			stopPropagation() {},
			...overrides,
		};
		for (const fn of this.listeners[type] || []) fn(event);
		return event;
	}
	matches(selector) {
		return selector.startsWith(".")
			? this.classList.contains(selector.slice(1))
			: this.tag === selector;
	}
	closest(selector) {
		let node = this;
		while (node) {
			if (node.matches(selector)) return node;
			node = node.parentNode;
		}
		return null;
	}
	querySelectorAll(selector) {
		const found = [];
		const walk = (node) => {
			for (const child of node.children) {
				if (child instanceof Element) {
					if (child.matches(selector)) found.push(child);
					walk(child);
				}
			}
		};
		walk(this);
		return found;
	}
	querySelector(selector) {
		return this.querySelectorAll(selector)[0] || null;
	}
	getBoundingClientRect() {
		return { left: 0, top: 0, width: 500, height: 500 };
	}
	setPointerCapture(id) {
		this.captured.push(id);
	}
}

export class Document {
	constructor() {
		this.byId = {};
	}
	register(id, tag = "div") {
		const element = new Element(tag, null);
		element.setAttribute("id", id);
		this.byId[id] = element;
		return element;
	}
	getElementById(id) {
		return this.byId[id] || null;
	}
	createElementNS(namespace, tag) {
		return new Element(tag, namespace);
	}
}

export function mount(dag, options, id = "graph") {
	if (typeof globalThis.initDAGGraph !== "function") loadInit();
	return _mount(dag, options, id);
}

function _mount(dag, options, id = "graph") {
	const document = new Document();
	const container = document.register(id);
	const data = document.register(id + "-data", "script");
	data.textContent = JSON.stringify(dag);
	globalThis.document = document;
	initDAGGraph(id, id + "-data", options);
	const svg = container.children.find((c) => c.tag === "svg");
	const nodes = svg.querySelectorAll(".graph-node");
	const byId = Object.fromEntries(nodes.map((n) => [n.dataset.id, n]));
	return {
		container,
		svg,
		nodes,
		byId,
		centre(node) {
			const [, x, y] = /translate\(([-\d.e]+),([-\d.e]+)\)/.exec(node.getAttribute("transform"));
			return [Number(x), Number(y)];
		},
		edges: () => svg.querySelectorAll(".graph-edge"),
	};
}

export const chain = {
	nodes: [
		{ id: "a", label: "A" },
		{ id: "b", label: "B" },
		{ id: "c", label: "C" },
	],
	edges: [
		{ from: "a", to: "b" },
		{ from: "b", to: "c" },
	],
};

