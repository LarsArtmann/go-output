// initDAGGraph renders an interactive Sugiyama-layered DAG visualization into
// the element identified by containerId. The DAG data (nodes + edges) is read
// from a JSON script element identified by dataScriptId.
//
// options is optional and may set:
//   direction: "TB" (top-to-bottom, default) or "LR" (left-to-right)
//   showEdgeLabels: true to draw Edge.Label text on the edge (default: tooltip only)
//   label: accessible name for the graph
//
// The function is idempotent: calling it multiple times on the same container
// is a no-op (it checks for an existing <svg> child).
// Layout constants (tune these to change the visual density):
//   nodeH        — node box height in SVG units (32)
//   padX/padY    — whitespace between the graph and its viewBox edge (50/50)
//   gapX         — horizontal gap between nodes in the same layer (24)
//   gapAcross    — gap between layer baselines (48)
//   narrowCharW  — estimated width of a normal text glyph (7.2)
//   wideCharW    — estimated width of a CJK/emoji glyph (11)
//   baryPasses   — adaptive barycenter sweep count: 2 when the graph is
//                  large (>300 nodes or >800 edges), else 4. Crossing
//                  reduction quality saturates quickly; large graphs trade
//                  the last two sweeps for speed.
function initDAGGraph(containerId, dataScriptId, options) {
  var options = options || {};
  var dir = options.direction || "TB";
  var horizontal = dir === "LR" || dir === "RL";
  var flipX = dir === "RL";
  var flipY = dir === "BT";

  var container = document.getElementById(containerId);
  if (!container || container.querySelector("svg")) return;

  var dataEl = document.getElementById(dataScriptId);
  if (!dataEl) return;

  var data;
  try {
    data = JSON.parse(dataEl.textContent);
  } catch (err) {
    container.innerHTML +=
      '<div class="panel-empty"><div class="empty-text">Invalid DAG data</div>' +
      '<div class="empty-hint">The embedded graph data could not be parsed</div></div>';
    return;
  }

  var nodes = data.nodes || [];
  var edges = data.edges || [];

  if (!nodes.length) {
    container.innerHTML +=
      '<div class="panel-empty"><div class="empty-icon">\u{1F5C2}</div>' +
      '<div class="empty-text">No nodes to display</div>' +
      '<div class="empty-hint">' +
      (options.emptyHint || "Add nodes to the DAG to see the graph") +
      "</div></div>";
    return;
  }

  // Build ID → index map and internal arrays. A duplicated ID binds to its last
  // occurrence.
  var idMap = {};
  nodes.forEach(function (n, i) {
    idMap[n.id] = i;
  });

  var nodeH = 32,
    padX = 50,
    padY = 50,
    gapX = 24,
    gapAcross = 48,
    narrowCharW = 7.2,
    wideCharW = 11,
    widePattern =
      /[\u1100-\u115F\u2E80-\uA4CF\uAC00-\uD7A3\uF900-\uFAFF\uFE30-\uFE4F\uFF00-\uFF60\uFFE0-\uFFE6\u{1F300}-\u{1FAFF}\u{20000}-\u{3FFFD}]/u;

  // labelWidth estimates the rendered width of a label by counting code points,
  // so surrogate pairs (emoji) count once and East Asian wide glyphs count
  // double. UTF-16 length over-estimates emoji and under-estimates CJK.
  function labelWidth(label) {
    var width = 0;
    for (var ch of label) width += widePattern.test(ch) ? wideCharW : narrowCharW;
    return Math.max(width + 20, 80);
  }

  var renderNodes = nodes.map(function (n) {
    var label = n.label || n.id;
    return {
      id: n.id,
      label: label,
      color: n.color || "var(--accent)",
      tooltip: n.tooltip || n.id,
      error: !!n.error,
      w: labelWidth(label),
      h: nodeH,
    };
  });

  // Edges with an unknown endpoint are dropped; duplicate From/To pairs are
  // deduplicated.
  var intEdges = [];
  var edgeSet = {};
  edges.forEach(function (e) {
    var s = idMap[e.from],
      t = idMap[e.to];
    if (s === undefined || t === undefined) return;
    var ek = s + "->" + t;
    if (edgeSet[ek]) return;
    edgeSet[ek] = true;
    intEdges.push({ source: s, target: t, label: e.label || "" });
  });

  // Phase 1: Rank assignment (longest path from roots via Kahn's algorithm).
  // Nodes on a cycle are never visited and stay at rank 0.
  var inDeg = new Array(renderNodes.length).fill(0);
  var adj = new Array(renderNodes.length).fill(null).map(function () {
    return [];
  });
  var radj = new Array(renderNodes.length).fill(null).map(function () {
    return [];
  });
  intEdges.forEach(function (e) {
    adj[e.source].push(e.target);
    radj[e.target].push(e.source);
    inDeg[e.target]++;
  });

  var rank = new Array(renderNodes.length).fill(0);
  var queue = [];
  var visited = {};
  renderNodes.forEach(function (_, i) {
    if (inDeg[i] === 0) {
      queue.push(i);
      visited[i] = true;
    }
  });
  while (queue.length) {
    var v = queue.shift();
    for (var k = 0; k < adj[v].length; k++) {
      var u = adj[v][k];
      rank[u] = Math.max(rank[u], rank[v] + 1);
      if (--inDeg[u] === 0) {
        queue.push(u);
        visited[u] = true;
      }
    }
  }
  renderNodes.forEach(function (_, i) {
    if (!visited[i]) rank[i] = 0;
  });

  var maxRank = 0;
  renderNodes.forEach(function (_, i) {
    maxRank = Math.max(maxRank, rank[i]);
  });

  // Lanes are the vertices the layout works on: one per real node, plus one
  // small dummy per layer that an edge skips. Dummies give a long edge a
  // routing point in every layer it crosses, so it bends around the nodes in
  // between instead of passing through them.
  var laneReal = [];
  var laneRank = [];
  var laneAlong = [];
  renderNodes.forEach(function (_, i) {
    laneReal.push(i);
    laneRank.push(rank[i]);
    laneAlong.push(renderNodes[i].w);
  });

  var laneEdges = [];
  var chains = [];
  intEdges.forEach(function (e) {
    var lanes = [e.source];
    var prev = e.source;
    for (var r = rank[e.source] + 1; r < rank[e.target]; r++) {
      var dummy = laneReal.length;
      laneReal.push(-1);
      laneRank.push(r);
      laneAlong.push(8);
      laneEdges.push({ source: prev, target: dummy });
      lanes.push(dummy);
      prev = dummy;
    }
    laneEdges.push({ source: prev, target: e.target });
    lanes.push(e.target);
    chains.push({ source: e.source, target: e.target, label: e.label, lanes: lanes });
  });

  var layers = new Array(maxRank + 1).fill(null).map(function () {
    return [];
  });
  laneRank.forEach(function (r, i) {
    layers[r].push(i);
  });

  var laneAdj = laneReal.map(function () {
    return [];
  });
  var laneRadj = laneReal.map(function () {
    return [];
  });
  laneEdges.forEach(function (e) {
    laneAdj[e.source].push(e.target);
    laneRadj[e.target].push(e.source);
  });

  function countCrossings() {
    var crossings = 0;
    for (var r = 0; r < layers.length - 1; r++) {
      var position = {};
      layers[r + 1].forEach(function (v, j) {
        position[v] = j;
      });
      var downs = [];
      layers[r].forEach(function (v, j) {
        laneAdj[v].forEach(function (u) {
          if (laneRank[u] === r + 1) downs.push([j, position[u]]);
        });
      });
      for (var a = 0; a < downs.length; a++) {
        for (var b = a + 1; b < downs.length; b++) {
          if (downs[a][1] > downs[b][1]) crossings++;
        }
      }
    }
    return crossings;
  }

  // Phase 2: Barycenter ordering (4-pass forward+backward). The ordering with
  // the fewest edge crossings is kept: barycenter passes do not converge
  // monotonically.
  var bestLayers = layers.map(function (layer) {
    return layer.slice();
  });
  var bestCrossings = countCrossings();
  // Adaptive pass count: crossing reduction is the expensive loop on big
  // graphs, so large inputs get fewer sweeps at near-identical quality.
  var baryPasses = renderNodes.length > 300 || intEdges.length > 800 ? 2 : 4;
  for (var pass = 0; pass < baryPasses; pass++) {
    var forward = pass % 2 === 0;
    for (
      var r = forward ? 1 : layers.length - 2;
      forward ? r < layers.length : r >= 0;
      forward ? r++ : r--
    ) {
      var layer = layers[r];
      var adjLayer = layers[forward ? r - 1 : r + 1];
      if (!adjLayer || !layer.length) continue;
      var posMap = {};
      adjLayer.forEach(function (u, j) {
        posMap[u] = j;
      });
      var bary = layer.map(function (v) {
        var neighbors = forward ? laneRadj[v] : laneAdj[v];
        if (!neighbors.length) return layer.indexOf(v);
        var positions = neighbors.map(function (n) {
          return posMap[n] !== undefined ? posMap[n] : 0;
        });
        return (
          positions.reduce(function (a, b) {
            return a + b;
          }, 0) / positions.length
        );
      });
      var idx = layer.map(function (_, i) {
        return i;
      });
      idx.sort(function (a, b) {
        return bary[a] - bary[b];
      });
      layers[r] = idx.map(function (i) {
        return layer[i];
      });
    }
    var crossings = countCrossings();
    if (crossings < bestCrossings) {
      bestCrossings = crossings;
      bestLayers = layers.map(function (l) {
        return l.slice();
      });
    }
  }
  layers = bestLayers;

  // Phase 3: Centered positions, then median-alignment sweeps to straighten
  // edges. Sweeps alternate direction so neither end of the graph is favoured.
  // A lane point lives in "layer space": u runs along a layer, v across layers.
  var pos = new Array(laneReal.length).fill(0);
  layers.forEach(function (layer) {
    var totalW =
      layer.reduce(function (s, v) {
        return s + laneAlong[v];
      }, 0) +
      (layer.length - 1) * gapX;
    var x = -totalW / 2;
    layer.forEach(function (v) {
      pos[v] = x + laneAlong[v] / 2;
      x += laneAlong[v] + gapX;
    });
  });
  for (var sweep = 0; sweep < 3; sweep++) {
    var downward = sweep % 2 === 0;
    for (
      var rr = downward ? 1 : layers.length - 2;
      downward ? rr < layers.length : rr >= 0;
      downward ? rr++ : rr--
    ) {
      layers[rr].forEach(function (v, ci) {
        var neighbors = downward ? laneRadj[v] : laneAdj[v];
        if (neighbors.length === 0) return;
        var sorted = neighbors
          .map(function (p) {
            return pos[p];
          })
          .sort(function (a, b) {
            return a - b;
          });
        var mid = sorted[Math.floor(sorted.length / 2)];
        var minL =
          ci > 0 ? pos[layers[rr][ci - 1]] + laneAlong[layers[rr][ci - 1]] / 2 + gapX : -Infinity;
        var maxR =
          ci < layers[rr].length - 1
            ? pos[layers[rr][ci + 1]] - laneAlong[layers[rr][ci + 1]] / 2 - gapX
            : Infinity;
        pos[v] = Math.max(minL, Math.min(maxR, mid));
      });
    }
  }

  // Map layer space to SVG space. In an LR layout the layers stack sideways but
  // the node box keeps its width (text stays horizontal), so along/across swap.
  function across(i) {
    if (laneReal[i] === -1) return 8;
    return horizontal ? renderNodes[laneReal[i]].w : nodeH;
  }
  var maxAcross = 0;
  laneReal.forEach(function (_, i) {
    maxAcross = Math.max(maxAcross, across(i));
  });
  var pitch = maxAcross + gapAcross;
  var totalV = maxRank * pitch + maxAcross;

  var uMin = Infinity,
    uMax = -Infinity;
  laneReal.forEach(function (_, i) {
    uMin = Math.min(uMin, pos[i] - laneAlong[i] / 2);
    uMax = Math.max(uMax, pos[i] + laneAlong[i] / 2);
  });
  var uCenter = (uMin + uMax) / 2;
  var boxW = (horizontal ? totalV : uMax - uMin) + padX * 2;
  var boxH = (horizontal ? uMax - uMin : totalV) + padY * 2;
  var boxX = -boxW / 2,
    boxY = -boxH / 2;

  // toX/toY place a lane point in SVG space; dv offsets it along the across
  // axis (positive = towards the next layer), in layer-space units.
  function laneV(i, dv) {
    return laneRank[i] * pitch + maxAcross / 2 + dv;
  }
  function toX(i, dv) {
    var x = horizontal ? boxX + padX + laneV(i, dv) : pos[i] - uCenter;
    return flipX ? -x : x;
  }
  function toY(i, dv) {
    var y = horizontal ? pos[i] - uCenter : -padY + laneV(i, dv);
    return flipY ? -y : y;
  }

  // Build SVG
  var ns = "http://www.w3.org/2000/svg";
  var svg = document.createElementNS(ns, "svg");
  svg.setAttribute("viewBox", boxX + " " + boxY + " " + boxW + " " + boxH);
  svg.setAttribute("role", "group");
  svg.setAttribute("aria-label", options.label || "DAG graph");
  svg.style.height = "100%";

  // Arrow markers are scoped to the container: SVG ids are document-global,
  // so two graphs on one page would otherwise share (or hide) each other's.
  var markerBase = containerId + "-dag-";
  var markerRef = "url(#" + markerBase + "arrow)";
  var markerHLRef = "url(#" + markerBase + "arrow-hl)";
  var defs = document.createElementNS(ns, "defs");
  [
    { id: markerBase + "arrow", fill: "var(--border-active)" },
    { id: markerBase + "arrow-hl", fill: "var(--accent)" },
  ].forEach(function (m) {
    var marker = document.createElementNS(ns, "marker");
    marker.setAttribute("id", m.id);
    marker.setAttribute("viewBox", "0 0 10 10");
    marker.setAttribute("refX", "10");
    marker.setAttribute("refY", "5");
    marker.setAttribute("markerWidth", "6");
    marker.setAttribute("markerHeight", "6");
    marker.setAttribute("orient", "auto");
    var p = document.createElementNS(ns, "path");
    p.setAttribute("d", "M 0 0 L 10 5 L 0 10 z");
    p.setAttribute("fill", m.fill);
    marker.appendChild(p);
    defs.appendChild(marker);
  });
  svg.appendChild(defs);

  // Layer depth labels (decorative).
  layers.forEach(function (layer, r) {
    if (!layer.length) return;
    var label = document.createElementNS(ns, "text");
    label.classList.add("graph-layer-label");
    label.setAttribute("aria-hidden", "true");
    var lx = flipX ? -boxX - 6 : boxX + 6;
    label.setAttribute("x", lx);
    if (flipX) label.setAttribute("text-anchor", "end");
    var ly = horizontal ? -padY + r * pitch + 16 : -padY + r * pitch + nodeH / 2 + 4;
    label.setAttribute("y", flipY ? -ly : ly);
    label.textContent = "L" + r;
    svg.appendChild(label);
  });

  // Each edge is a cubic bezier chain through its routing points (source,
  // dummies, target).
  function routePath(points) {
    var d = "M " + points[0][0] + " " + points[0][1];
    for (var i = 1; i < points.length; i++) {
      var from = points[i - 1],
        to = points[i];
      var dv = (to[1] - from[1]) * 0.4;
      d +=
        " C " +
        from[0] +
        " " +
        (from[1] + dv) +
        ", " +
        to[0] +
        " " +
        (to[1] - dv) +
        ", " +
        to[0] +
        " " +
        to[1];
    }
    return d;
  }

  var edgeEls = [];
  chains.forEach(function (chain) {
    // Exit below the source, enter above the target, pass through each dummy.
    var last = chain.lanes.length - 1;
    var points = chain.lanes.map(function (lane, i) {
      var dv = i === 0 ? across(lane) / 2 : i === last ? -across(lane) / 2 : 0;
      return [toX(lane, dv), toY(lane, dv)];
    });
    var g = document.createElementNS(ns, "g");
    g.classList.add("graph-edge");
    g.dataset.source = chain.source;
    g.dataset.target = chain.target;
    var p = document.createElementNS(ns, "path");
    p.setAttribute("d", routePath(points));
    p.setAttribute("marker-end", markerRef);
    g.appendChild(p);

    if (chain.label) {
      g.dataset.label = chain.label;
      var title = document.createElementNS(ns, "title");
      title.textContent = chain.label;
      g.appendChild(title);
      if (options.showEdgeLabels) {
        var a = points[Math.floor((points.length - 1) / 2)],
          b = points[Math.floor((points.length - 1) / 2) + 1];
        var text = document.createElementNS(ns, "text");
        text.classList.add("graph-edge-label");
        text.setAttribute("aria-hidden", "true");
        text.setAttribute("x", (a[0] + b[0]) / 2);
        text.setAttribute("y", (a[1] + b[1]) / 2);
        text.setAttribute("text-anchor", "middle");
        text.textContent = chain.label;
        g.appendChild(text);
      }
    }

    svg.appendChild(g);
    edgeEls.push(g);
  });

  // Nodes with left color accent bar
  var nodeEls = {};
  renderNodes.forEach(function (n, i) {
    var cx = toX(i, 0),
      cy = toY(i, 0);
    var g = document.createElementNS(ns, "g");
    g.setAttribute("transform", "translate(" + (cx - n.w / 2) + "," + (cy - nodeH / 2) + ")");
    g.classList.add("graph-node");
    g.dataset.id = i;
    g.setAttribute("tabindex", "0");
    g.setAttribute("role", "button");
    g.setAttribute("aria-label", n.tooltip);
    g.setAttribute("aria-pressed", "false");

    var rect = document.createElementNS(ns, "rect");
    rect.setAttribute("width", n.w);
    rect.setAttribute("height", nodeH);
    rect.setAttribute("fill", "var(--surface)");
    rect.setAttribute("stroke", n.color);
    g.appendChild(rect);

    var accent = document.createElementNS(ns, "rect");
    accent.setAttribute("width", 4);
    accent.setAttribute("height", nodeH);
    accent.setAttribute("fill", n.color);
    g.appendChild(accent);

    if (n.error) {
      var dot = document.createElementNS(ns, "circle");
      dot.setAttribute("cx", n.w - 8);
      dot.setAttribute("cy", 8);
      dot.setAttribute("r", 4);
      dot.setAttribute("fill", "var(--error)");
      dot.setAttribute("stroke", "var(--bg-elevated)");
      dot.setAttribute("stroke-width", 1.5);
      g.appendChild(dot);
    }

    var text = document.createElementNS(ns, "text");
    text.setAttribute("x", n.w / 2 + 2);
    text.setAttribute("y", nodeH / 2);
    text.setAttribute("text-anchor", "middle");
    text.setAttribute("dominant-baseline", "central");
    text.textContent = n.label;
    g.appendChild(text);

    svg.appendChild(g);
    nodeEls[i] = g;
  });

  container.appendChild(svg);

  // Pan & Zoom
  var vb = { x: boxX, y: boxY, w: boxW, h: boxH };
  var hashTimer = null;

  function applyVB() {
    svg.setAttribute("viewBox", vb.x + " " + vb.y + " " + vb.w + " " + vb.h);
    scheduleHashWrite();
  }

  // Deep-linking: keep the current view-box in the URL hash so a zoomed
  // region survives a reload or can be shared. Debounced, best-effort —
  // embedded pages and non-browser hosts simply skip it.
  function scheduleHashWrite() {
    if (typeof location === "undefined" || typeof history === "undefined") return;
    if (hashTimer) clearTimeout(hashTimer);
    hashTimer = setTimeout(function () {
      try {
        var h =
          containerId +
          "=" +
          [vb.x, vb.y, vb.w, vb.h]
            .map(function (n) {
              return Math.round(n * 100) / 100;
            })
            .join(",");
        history.replaceState(null, "", "#" + h);
      } catch (err) {
        /* sandboxed or non-browser host: deep-linking is best-effort */
      }
    }, 300);
  }
  try {
    if (typeof location !== "undefined" && location.hash) {
      var m = location.hash
        .slice(1)
        .match(new RegExp("^" + containerId + "=(-?[\\d.]+),(-?[\\d.]+),(-?[\\d.]+),(-?[\\d.]+)$"));
      if (m) {
        vb = { x: +m[1], y: +m[2], w: Math.max(50, +m[3]), h: Math.max(30, +m[4]) };
      }
    }
  } catch (err) {
    /* non-browser host */
  }
  function zoomAt(cx, cy, factor) {
    var nw = Math.max(50, vb.w * factor),
      nh = Math.max(30, vb.h * factor);
    vb.x = cx - (cx - vb.x) * (nw / vb.w);
    vb.y = cy - (cy - vb.y) * (nh / vb.h);
    vb.w = nw;
    vb.h = nh;
    applyVB();
  }
  svg.addEventListener(
    "wheel",
    function (e) {
      e.preventDefault();
      var rect = svg.getBoundingClientRect();
      var mx = vb.x + ((e.clientX - rect.left) / rect.width) * vb.w;
      var my = vb.y + ((e.clientY - rect.top) / rect.height) * vb.h;
      zoomAt(mx, my, e.deltaY > 0 ? 1.12 : 1 / 1.12);
    },
    { passive: false },
  );

  // Mouse panning uses pointer capture on the SVG, so no listener outlives it.
  var drag = null;
  svg.addEventListener("pointerdown", function (e) {
    if (e.pointerType !== "mouse" || e.button !== 0) return;
    if (e.target.closest(".graph-node")) return;
    drag = { x: e.clientX, y: e.clientY, vx: vb.x, vy: vb.y };
    svg.setPointerCapture(e.pointerId);
  });
  svg.addEventListener("pointermove", function (e) {
    if (!drag) return;
    var rect = svg.getBoundingClientRect();
    vb.x = drag.vx - ((e.clientX - drag.x) / rect.width) * vb.w;
    vb.y = drag.vy - ((e.clientY - drag.y) / rect.height) * vb.h;
    applyVB();
  });
  ["pointerup", "pointercancel"].forEach(function (type) {
    svg.addEventListener(type, function () {
      drag = null;
    });
  });

  // Touch support: 1-finger pan, 2-finger pinch-zoom
  var touchDrag = null;
  svg.addEventListener(
    "touchstart",
    function (e) {
      if (e.target.closest(".graph-node")) return;
      e.preventDefault();
      if (e.touches.length === 1) {
        touchDrag = { x: e.touches[0].clientX, y: e.touches[0].clientY, vx: vb.x, vy: vb.y };
      } else if (e.touches.length === 2) {
        var dx = e.touches[0].clientX - e.touches[1].clientX;
        var dy = e.touches[0].clientY - e.touches[1].clientY;
        var rect = svg.getBoundingClientRect();
        var mx = (e.touches[0].clientX + e.touches[1].clientX) / 2;
        var my = (e.touches[0].clientY + e.touches[1].clientY) / 2;
        touchDrag = {
          pinch: Math.hypot(dx, dy),
          vw: vb.w,
          vh: vb.h,
          cx: vb.x + ((mx - rect.left) / rect.width) * vb.w,
          cy: vb.y + ((my - rect.top) / rect.height) * vb.h,
        };
      }
    },
    { passive: false },
  );
  svg.addEventListener(
    "touchmove",
    function (e) {
      if (!touchDrag) return;
      e.preventDefault();
      var rect = svg.getBoundingClientRect();
      if (e.touches.length === 1 && touchDrag.vx !== undefined) {
        vb.x = touchDrag.vx - ((e.touches[0].clientX - touchDrag.x) / rect.width) * vb.w;
        vb.y = touchDrag.vy - ((e.touches[0].clientY - touchDrag.y) / rect.height) * vb.h;
        applyVB();
      } else if (e.touches.length === 2 && touchDrag.pinch) {
        var dx = e.touches[0].clientX - e.touches[1].clientX;
        var dy = e.touches[0].clientY - e.touches[1].clientY;
        var dist = Math.hypot(dx, dy);
        var factor = touchDrag.pinch / dist;
        var nw = Math.max(50, touchDrag.vw * factor);
        var nh = Math.max(30, touchDrag.vh * factor);
        // Scale around the gesture midpoint, not the view-box centre: the
        // point between the fingers stays fixed under the zoom.
        vb.x = touchDrag.cx - (touchDrag.cx - vb.x) * (nw / touchDrag.vw);
        vb.y = touchDrag.cy - (touchDrag.cy - vb.y) * (nh / touchDrag.vh);
        vb.w = nw;
        vb.h = nh;
        applyVB();
      }
    },
    { passive: false },
  );
  svg.addEventListener("touchend", function (e) {
    // One finger lifting from a pinch re-arms single-finger pan from the
    // remaining touch, so the gesture continues instead of dying.
    if (e.touches.length === 1 && !e.touches[0].target.closest(".graph-node")) {
      var t = e.touches[0];
      touchDrag = { x: t.clientX, y: t.clientY, vx: vb.x, vy: vb.y };
    } else {
      touchDrag = null;
    }
  });
  svg.addEventListener("touchcancel", function () {
    touchDrag = null;
  });

  // Zoom control buttons
  var zoomIn = container.querySelector(".graph-zoom-in");
  var zoomOut = container.querySelector(".graph-zoom-out");
  var graphFit = container.querySelector(".graph-fit");
  if (zoomIn)
    zoomIn.addEventListener("click", function () {
      zoomAt(vb.x + vb.w / 2, vb.y + vb.h / 2, 1 / 1.4);
    });
  if (zoomOut)
    zoomOut.addEventListener("click", function () {
      zoomAt(vb.x + vb.w / 2, vb.y + vb.h / 2, 1.4);
    });
  if (graphFit)
    graphFit.addEventListener("click", function () {
      vb = { x: boxX, y: boxY, w: boxW, h: boxH };
      applyVB();
    });

  // Click-to-highlight: the selected node plus everything upstream and
  // downstream of it stays lit; unrelated nodes and edges are dimmed.
  var selected = null;
  function reach(start, next) {
    var seen = {};
    var stack = [start];
    seen[start] = true;
    while (stack.length) {
      var current = stack.pop();
      next[current].forEach(function (neighbor) {
        if (seen[neighbor]) return;
        seen[neighbor] = true;
        stack.push(neighbor);
      });
    }
    return seen;
  }
  function clearHL() {
    Object.keys(nodeEls).forEach(function (id) {
      nodeEls[id].classList.remove("highlighted", "dimmed");
      nodeEls[id].setAttribute("aria-pressed", "false");
    });
    edgeEls.forEach(function (g) {
      g.classList.remove("highlighted", "dimmed");
      g.querySelector("path").setAttribute("marker-end", markerRef);
    });
    selected = null;
  }
  function select(nid) {
    var downstream = reach(nid, adj);
    var upstream = reach(nid, radj);
    Object.keys(nodeEls).forEach(function (oid) {
      var k = parseInt(oid);
      var og = nodeEls[oid];
      var connected = !!downstream[k] || !!upstream[k];
      og.classList.toggle("dimmed", !connected);
      og.classList.toggle("highlighted", k === nid);
      og.setAttribute("aria-pressed", k === nid ? "true" : "false");
    });
    edgeEls.forEach(function (eg) {
      var s = parseInt(eg.dataset.source),
        t = parseInt(eg.dataset.target);
      // The conjunctions yield undefined (not false) for unconnected endpoints.
      var isHL = !!((downstream[s] && downstream[t]) || (upstream[s] && upstream[t]));
      eg.classList.toggle("dimmed", !isHL);
      eg.classList.toggle("highlighted", isHL);
      eg.querySelector("path").setAttribute("marker-end", isHL ? markerHLRef : markerRef);
    });
    selected = nid;
    announce(renderNodes[nid].label + " selected");
  }
  Object.keys(nodeEls).forEach(function (id) {
    var g = nodeEls[id];
    function toggle() {
      var nid = parseInt(id);
      if (selected === nid) clearHL();
      else select(nid);
    }
    g.addEventListener("click", function (e) {
      e.stopPropagation();
      toggle();
    });
    // Enter fires on keydown and Space on keyup, matching native <button>.
    g.addEventListener("keydown", function (e) {
      if (e.key === "Enter") {
        e.preventDefault();
        toggle();
      } else if (e.key === " ") {
        e.preventDefault();
      }
    });
    g.addEventListener("keyup", function (e) {
      if (e.key === " ") {
        e.preventDefault();
        toggle();
      }
    });
  });
  svg.addEventListener("click", function (e) {
    if (!e.target.closest(".graph-node")) clearHL();
  });

  // Live region + keyboard interaction. The live region div is rendered by
  // the template inside the container; announcements are polite and also
  // fire on selection changes.
  var liveRegion = container.querySelector(".graph-live");
  function announce(msg) {
    if (liveRegion) liveRegion.textContent = msg;
  }

  function nodeCenter(i) {
    return { x: toX(i, 0), y: toY(i, 0) };
  }

  // nearestNode picks the node closest to the focused one in the arrow's
  // direction: nodes behind or exactly beside (delta <= 2 units on the
  // primary axis) are skipped, then the ranking prefers small primary and
  // secondary offsets.
  function nearestNode(fromId, key) {
    var from = nodeCenter(fromId);
    var best = null;
    var bestScore = Infinity;
    renderNodes.forEach(function (_, i) {
      if (i === fromId) return;
      var c = nodeCenter(i);
      var dx = c.x - from.x;
      var dy = c.y - from.y;
      var primary;
      var secondary;
      if (key === "ArrowRight") {
        primary = dx;
        secondary = Math.abs(dy);
        if (primary <= 2) return;
      } else if (key === "ArrowLeft") {
        primary = -dx;
        secondary = Math.abs(dy);
        if (primary <= 2) return;
      } else if (key === "ArrowDown") {
        primary = dy;
        secondary = Math.abs(dx);
        if (primary <= 2) return;
      } else {
        primary = -dy;
        secondary = Math.abs(dx);
        if (primary <= 2) return;
      }
      var score = primary + secondary * 2;
      if (score < bestScore) {
        bestScore = score;
        best = i;
      }
    });
    return best;
  }

  svg.addEventListener(
    "keydown",
    function (e) {
      var center = { x: vb.x + vb.w / 2, y: vb.y + vb.h / 2 };
      if (e.key === "+" || e.key === "=") {
        e.preventDefault();
        zoomAt(center.x, center.y, 1 / 1.25);
        announce("Zoomed in to " + Math.round((boxW / vb.w) * 100) + "%");
      } else if (e.key === "-" || e.key === "_") {
        e.preventDefault();
        zoomAt(center.x, center.y, 1.25);
        announce("Zoomed out to " + Math.round((boxW / vb.w) * 100) + "%");
      } else if (e.key.indexOf("Arrow") === 0) {
        e.preventDefault();
        var active = document.activeElement;
        if (active && active.classList && active.classList.contains("graph-node")) {
          var from = parseInt(active.dataset.id, 10);
          var next = nearestNode(from, e.key);
          if (next !== null) {
            nodeEls[next].focus();
            select(next);
            announce("Node " + renderNodes[next].label);
            return;
          }
          announce("No node in that direction; panning instead");
        }
        var dx = (e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0) * vb.w * 0.15;
        var dy = (e.key === "ArrowUp" ? -1 : e.key === "ArrowDown" ? 1 : 0) * vb.h * 0.15;
        vb.x += dx;
        vb.y += dy;
        applyVB();
      }
    },
  );

  // Search filter: dim nodes whose id or label does not match; edges dim
  // when neither endpoint matches. Clearing the query restores everything.
  var searchInput = container.querySelector(".graph-search-input");
  if (searchInput) {
    searchInput.addEventListener("input", function () {
      var q = searchInput.value.trim().toLowerCase();
      var match = [];
      renderNodes.forEach(function (n, i) {
        var hay = (n.id + " " + n.label).toLowerCase();
        match[i] = !q || hay.indexOf(q) !== -1;
        nodeEls[i].classList.toggle("dimmed", !match[i]);
      });
      edgeEls.forEach(function (eg) {
        var s = parseInt(eg.dataset.source, 10);
        var t = parseInt(eg.dataset.target, 10);
        eg.classList.toggle("dimmed", !!q && !match[s] && !match[t]);
      });
      var hits = match.filter(Boolean).length;
      announce(q ? hits + " node(s) match" : "Filter cleared");
    });
  }

  // Post-mount: measure real text widths (getComputedTextLength) and clip
  // labels wider than their node box with an ellipsis. The estimate-driven
  // box width stays; only the visual text clips, so wide glyphs (CJK,
  // emoji) that the estimator mis-counts render correctly.
  renderNodes.forEach(function (n, i) {
    var text = nodeEls[i].querySelector("text");
    if (!text || typeof text.getComputedTextLength !== "function") return;
    var real = text.getComputedTextLength();
    if (!real) return;
    var avail = n.w - 12;
    if (real <= avail) return;
    var label = n.label;
    while (label.length > 1) {
      text.textContent = label + "\u2026";
      if (text.getComputedTextLength() <= avail) break;
      label = label.slice(0, -1);
    }
    text.textContent = label + "\u2026";
    var title = nodeEls[i].querySelector("title") || document.createElementNS(ns, "title");
    title.textContent = n.label;
    if (!title.parentNode) nodeEls[i].insertBefore(title, text);
  });
}
