const canvas = document.getElementById("graphContainer");
const gl = canvas.getContext("webgl2");
gl.enable(gl.BLEND);
gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);

if (!gl) {
  throw new Error("no webGL, better luck next computer.");
}

const loadGraphButton = document.getElementById("loadGraph");
const playbackButton = document.getElementById("playback");
const animationSlider = document.getElementById("animation-slider");
const previousTurnButton = document.getElementById("btn-prev");
const nextTurnButton = document.getElementById("btn-next");
const turnDisplay = document.getElementById("turn-display");
const turnsElement = document.querySelector(".turns");
const toggleUnusedButton = document.getElementById("toggleVisibility")

let graphLoaded = false;
let graphLoading = false;
let graphResources = null;
let graphAbortController = null;
let currentTurn = 0;
let turnCount = 0;
let animationTurns = [];
let animationFrame = null;
let showUnusedGraph = true;

let graphYaw = 0;
let graphPitch = 0;
let graphDragging = false;
let previousPointerX = 0;
let previousPointerY = 0;
let graphZoom = 0.75;

const rotationSensitivity = 0.01;
const minimumPitch = -Math.PI / 2 + 0.05;
const maximumPitch = Math.PI / 2 - 0.05;

turnCount = Number(turnsElement.dataset.turnCount) || 0;
animationSlider.max = turnCount;

gl.viewport(0, 0, canvas.width, canvas.height);
gl.clearColor(0.05, 0.05, 0.08, 1.0);
gl.clear(gl.COLOR_BUFFER_BIT);

const vertexShaderSource = `#version 300 es
  precision highp float;
  layout(location = 0) in vec3 rawPosition;

  uniform vec2 coordinateMin;
  uniform vec2 coordinateMax;

  const float padding = 0.05;
  const float timeDepth = 0.5;
  uniform uint layerCount;

  uniform mat4 modelMatrix;
  uniform mat4 projectionMatrix;

  void main() {
   gl_PointSize = 12.0;
   vec2 coordinateRange =
         coordinateMax - coordinateMin;
   vec2 xy = vec2(
         coordinateRange.x > 0.0
             ? (rawPosition.x - coordinateMin.x) /
                 coordinateRange.x
             : 0.5,

         coordinateRange.y > 0.0
             ? (rawPosition.y - coordinateMin.y) /
                 coordinateRange.y
             : 0.5
     );
    xy = xy * 2.0-1.0;
    xy *= 1.0 - 2.0 * padding;
    float z = 0.0;
    if (layerCount > 1u) {
    z = rawPosition.z / float(layerCount -1u);
    z = z * 2.0 - 1.0;
    z *= timeDepth;
    }
    vec4 localPosition = vec4(xy,z,1.0);

    gl_Position = projectionMatrix*modelMatrix*localPosition;
  }
  `;

const fragmentShaderSource = `#version 300 es
  precision mediump float;
  uniform bool drawingStations;
  uniform vec4 drawingColor;
  out vec4 outputColor;

  void main() {
    if (drawingStations) {
      vec2 fromCenter = gl_PointCoord - vec2(0.5);
      if (dot(fromCenter, fromCenter) > 0.25) {
        discard;
      }
    }
    outputColor = drawingColor;
  }
  `;

function createLayerPlaneVertices(graph) {
  const vertices = [];
  const layerTimes = new Set();
  for (let station = 0; station < graph.usedStationCount; station++) {
    layerTimes.add(graph.stationCoordinates[station * 3 + 2]);
  }

  for (const z of [...layerTimes].sort((a, b) => a - b)) {
    vertices.push(
      graph.bMinX,
      graph.bMinY,
      z,
      graph.bMaxX,
      graph.bMinY,
      z,
      graph.bMaxX,
      graph.bMaxY,
      z,

      graph.bMinX,
      graph.bMinY,
      z,
      graph.bMaxX,
      graph.bMaxY,
      z,
      graph.bMinX,
      graph.bMaxY,
      z,
    );
  }
  return new Float32Array(vertices);
}

function createRotationMatrix(pitch, yaw, scale) {
  const cx = Math.cos(pitch);
  const sx = Math.sin(pitch);
  const cy = Math.cos(yaw);
  const sy = Math.sin(yaw);

  return new Float32Array([
    scale * cy,
    scale * sx * sy,
    scale * -cx * sy,
    0,

    0,
    scale * cx,
    scale * sx,
    0,

    scale * sy,
    scale * -sx * cy,
    scale * cx * cy,
    0,

    0,
    0,
    0,
    1,
  ]);
}

function clamp(value, minimum, maximum) {
  return Math.max(minimum, Math.min(value, maximum));
}

async function fetchAnimationTurns(signal) {
  const response = await fetch("/api/trains", { signal });

  if (!response.ok) {
    throw new Error(`train turn request failed: ${response.status}`);
  }
  const turns = await response.json();

  if (!Array.isArray(turns)) {
    throw new Error("Invalid train turn response");
  }
  return turns;
}

const program = gl.createProgram();

function compileShader(type, source) {
  const shader = gl.createShader(type);
  gl.shaderSource(shader, source);
  gl.compileShader(shader);

  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    throw new Error(gl.getShaderInfoLog(shader));
  }
  return shader;
}

gl.attachShader(program, compileShader(gl.VERTEX_SHADER, vertexShaderSource));
gl.attachShader(
  program,
  compileShader(gl.FRAGMENT_SHADER, fragmentShaderSource),
);
gl.linkProgram(program);

if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
  throw new Error(gl.getProgramInfoLog(program));
}

gl.useProgram(program);

async function fetchGraph(signal) {
  const response = await fetch("/api/graph", { signal });

  if (!response.ok) {
    throw new Error(`graph request failed: ${response.status}`);
  }

  const buffer = await response.arrayBuffer();

  const header = new DataView(buffer);

  const usedStationValueCount = header.getUint32(0, true);
  const unusedStationValueCount = header.getUint32(4, true);
  const usedEdgeIndexCount = header.getUint32(8, true);
  const unusedEdgeIndexCount = header.getUint32(12, true);
  const sMinX = header.getUint16(16, true);
  const sMinY = header.getUint16(18, true);
  const sMaxX = header.getUint16(20, true);
  const sMaxY = header.getUint16(22, true);
  const bMinX = header.getUint16(24, true);
  const bMinY = header.getUint16(26, true);
  const bMaxX = header.getUint16(28, true);
  const bMaxY = header.getUint16(30, true);
  const layerCount = header.getUint16(32, true);
  const startVertexCount = header.getUint16(34, true);
  const endVertexCount = header.getUint16(36, true);
  const usedEdgeCount = usedEdgeIndexCount / 2;
  const usedEdgeSpace = usedEdgeCount * 4;

  const usedStationCount = usedStationValueCount / 3;
  const unusedStationCount = unusedStationValueCount / 3;

  const totalStationValueCount =
    usedStationValueCount + unusedStationValueCount;
  const totalEdgeIndexCount = usedEdgeIndexCount + unusedEdgeIndexCount;

  const durationOffset = 40;

  const usedEdgeDurations = new Uint32Array(
    buffer,
    durationOffset,
    usedEdgeCount,
  );

  const usedStationOffset = 40 + usedEdgeSpace;

  const stationCoordinates = new Uint16Array(
    buffer,
    usedStationOffset,
    totalStationValueCount,
  );

  const edgeOffset = 40 + totalStationValueCount * 2 + usedEdgeSpace;

  const edgeIndices = new Uint16Array(buffer, edgeOffset, totalEdgeIndexCount);

  return {
    edgeIndices,
    stationCoordinates,
    usedEdgeDurations,

    usedStationCount,
    unusedStationCount,
    usedEdgeIndexCount,
    unusedEdgeIndexCount,

    sMinX,
    sMinY,
    sMaxX,
    sMaxY,
    bMinX,
    bMinY,
    bMaxX,
    bMaxY,

    layerCount,
    startVertexCount,
    endVertexCount,
  };
}

function createGraphResources(graph) {
  const vertexArray = gl.createVertexArray();
  const stationBuffer = gl.createBuffer();
  const edgeBuffer = gl.createBuffer();
  const trainVertexArray = gl.createVertexArray();
  const trainBuffer = gl.createBuffer();

  const layerPlaneVertexArray = gl.createVertexArray();
  const layerPlaneBuffer = gl.createBuffer();
  const layerPlaneVertices = createLayerPlaneVertices(graph);

  gl.bindVertexArray(layerPlaneVertexArray);
  gl.bindBuffer(gl.ARRAY_BUFFER, layerPlaneBuffer);

  gl.bufferData(gl.ARRAY_BUFFER, layerPlaneVertices, gl.STATIC_DRAW);

  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);

  gl.bindVertexArray(trainVertexArray);
  gl.bindBuffer(gl.ARRAY_BUFFER, trainBuffer);

  gl.bufferData(
    gl.ARRAY_BUFFER,
    3 * Float32Array.BYTES_PER_ELEMENT,
    gl.DYNAMIC_DRAW,
  );

  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);

  gl.bindVertexArray(vertexArray);

  gl.bindBuffer(gl.ARRAY_BUFFER, stationBuffer);

  gl.bufferData(gl.ARRAY_BUFFER, graph.stationCoordinates, gl.STATIC_DRAW);

  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, 3, gl.UNSIGNED_SHORT, false, 0, 0);

  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, edgeBuffer);
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, graph.edgeIndices, gl.STATIC_DRAW);

  return {
    vertexArray,
    stationBuffer,
    edgeBuffer,
    trainVertexArray,
    trainBuffer,

    layerPlaneVertexArray,
    layerPlaneBuffer,
    layerPlaneVertexCount: layerPlaneVertices.length / 3,

    usedEdgeDurations: graph.usedEdgeDurations,
    layerCount: graph.layerCount,

    edgeIndices: graph.edgeIndices,
    stationCoordinates: graph.stationCoordinates,
    usedStationCount: graph.usedStationCount,
    startVertexCount: graph.startVertexCount,
    endVertexCount: graph.endVertexCount,
    unusedStationCount: graph.unusedStationCount,
    usedEdgeIndexCount: graph.usedEdgeIndexCount,
    unusedEdgeIndexCount: graph.unusedEdgeIndexCount,

    smallBounds: {
      minX: graph.sMinX,
      minY: graph.sMinY,
      maxX: graph.sMaxX,
      maxY: graph.sMaxY,
    },

    bigBounds: {
      minX: graph.bMinX,
      minY: graph.bMinY,
      maxX: graph.bMaxX,
      maxY: graph.bMaxY,
    },
  };
}

const uniforms = {
  drawingStations: gl.getUniformLocation(program, "drawingStations"),
  drawingColor: gl.getUniformLocation(program, "drawingColor"),
  coordinateMin: gl.getUniformLocation(program, "coordinateMin"),
  coordinateMax: gl.getUniformLocation(program, "coordinateMax"),
  layerCount: gl.getUniformLocation(program, "layerCount"),
  modelMatrix: gl.getUniformLocation(program, "modelMatrix"),
  projectionMatrix: gl.getUniformLocation(program, "projectionMatrix"),
};

const identityMatrix = new Float32Array([
  1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1,
]);

function drawLayerPlanes(resources) {
  const planeCount = resources.layerPlaneVertexCount / 6;
  if (planeCount === 0) {
    return;
  }

  gl.bindVertexArray(resources.layerPlaneVertexArray);
  gl.uniform1i(uniforms.drawingStations, 0);

  const alpha = Math.min(0.07, 0.4 / planeCount);

  gl.uniform4f(uniforms.drawingColor, 0.18, 0.28, 0.42, alpha);

  gl.drawArrays(gl.TRIANGLES, 0, resources.layerPlaneVertexCount);
}

function drawScene(turn, progress) {
  if (!graphResources) {
    return;
  }

  progress = Number.isFinite(progress) ? progress : 0;
  progress = Math.max(0, Math.min(progress, 1));

  const modelMatrix = createRotationMatrix(graphPitch, graphYaw, graphZoom);
  const bounds = showUnusedGraph ? graphResources.bigBounds : graphResources.smallBounds;


  gl.clear(gl.COLOR_BUFFER_BIT);
  gl.useProgram(program);
  gl.bindVertexArray(graphResources.vertexArray);

  gl.uniform2f(uniforms.coordinateMin, bounds.minX, bounds.minY);
  gl.uniform2f(uniforms.coordinateMax, bounds.maxX, bounds.maxY);
  gl.uniform1ui(uniforms.layerCount, graphResources.layerCount);

  gl.uniformMatrix4fv(uniforms.modelMatrix, false, modelMatrix);
  gl.uniformMatrix4fv(uniforms.projectionMatrix, false, identityMatrix);

  drawLayerPlanes(graphResources);
  drawNetwork(graphResources,showUnusedGraph);
  drawTrains(graphResources, turn, progress);
}

function drawNetwork(resources,showUnused) {
  gl.bindVertexArray(resources.vertexArray);
  const bytesPerIndex = Uint16Array.BYTES_PER_ELEMENT;

  gl.uniform1i(uniforms.drawingStations, 0);

  if (showUnused) {
    gl.uniform4f(uniforms.drawingColor, 0.3, 0.3, 0.4, 1.0);

    gl.drawElements(
      gl.LINES,
      resources.unusedEdgeIndexCount,
      gl.UNSIGNED_SHORT,
      resources.usedEdgeIndexCount * bytesPerIndex,
    );
  }

  gl.uniform4f(uniforms.drawingColor, 0.2, 0.6, 1.0, 1.0);
  gl.drawElements(gl.LINES, resources.usedEdgeIndexCount, gl.UNSIGNED_SHORT, 0);

  gl.uniform1i(uniforms.drawingStations, 1);

  if (showUnused) {
    gl.uniform4f(uniforms.drawingColor, 0.45, 0.45, 0.5, 1.0);

    gl.drawArrays(
      gl.POINTS,
      resources.usedStationCount,
      resources.unusedStationCount,
    );
  }
  gl.uniform4f(uniforms.drawingColor, 1.0, 0.75, 0.2, 1.0);
  gl.drawArrays(gl.POINTS, 0, resources.usedStationCount);

  if (resources.startVertexCount > 0) {
    gl.uniform4f(uniforms.drawingColor, 0.2, 0.6, 1.0, 1.0);
    gl.drawArrays(gl.POINTS, 0, resources.startVertexCount);
  }
  if (resources.endVertexCount > 0) {
    gl.uniform4f(uniforms.drawingColor, 0.2, 0.85, 0.35, 1.0);
    gl.drawArrays(
      gl.POINTS,
      resources.startVertexCount,
      resources.endVertexCount,
    );
  }
}

function drawTrains(resources, turn, progress) {
  if (resources.usedStationCount === 0) {
    return;
  }
  const animationTurn = animationTurns.find((entry) => entry.turn === turn);
  const moves = animationTurn?.moves;
  if (!moves || moves.length === 0) {
    return;
  }

  progress = Number.isFinite(progress) ? progress : 0;
  progress = Math.max(0, Math.min(progress, 1));

  gl.bindVertexArray(resources.trainVertexArray);
  gl.bindBuffer(gl.ARRAY_BUFFER, resources.trainBuffer);

  gl.uniform1i(uniforms.drawingStations, 1);
  gl.uniform4f(uniforms.drawingColor, 1.0, 0.15, 0.15, 1.0);

  for (const move of moves) {
    const edgeOffset = move.edge * 2;
    let sourceIndex = resources.edgeIndices[edgeOffset];
    let destinationIndex = resources.edgeIndices[edgeOffset + 1];

    if (move.direction === 1) {
      [sourceIndex, destinationIndex] = [destinationIndex, sourceIndex];
    }

    const sourceOffset = sourceIndex * 3;
    const destinationOffset = destinationIndex * 3;

    const source = resources.stationCoordinates.subarray(
      sourceOffset,
      sourceOffset + 3,
    );
    const destination = resources.stationCoordinates.subarray(
      destinationOffset,
      destinationOffset + 3,
    );

    const duration = Number(move.duration);
    const elapsed = Number(move.elapsed) || 0;
    const moveProgress = Number.isFinite(duration) && duration > 0
      ? Math.max(0, Math.min((elapsed + progress) / duration, 1))
      : progress;

    const trainPosition = new Float32Array([
      source[0] + (destination[0] - source[0]) * moveProgress,
      source[1] + (destination[1] - source[1]) * moveProgress,
      source[2] + (destination[2] - source[2]) * moveProgress,
    ]);

    gl.bufferSubData(gl.ARRAY_BUFFER, 0, trainPosition);

    gl.drawArrays(gl.POINTS, 0, 1);
  }
}

function setTurn(nextTurn) {
  const requestedTurn = Number(nextTurn);

  currentTurn = Math.max(0, Math.min(requestedTurn, turnCount));
  animationSlider.value = currentTurn;
  turnDisplay.textContent = `Turn ${currentTurn} / ${turnCount}`;

  drawScene(currentTurn);
}

animationSlider.addEventListener("input", () => {
  stopPlayback();
  setTurn(animationSlider.value);
});

previousTurnButton.addEventListener("click", () => {
  stopPlayback();
  setTurn(currentTurn - 1);
});

nextTurnButton.addEventListener("click", () => {
  stopPlayback();
  animateNextTurn();
});

drawScene(0, 0);

async function loadGraph() {
  if (graphLoaded || graphLoading) {
    return;
  }
  graphLoading = true;
  loadGraphButton.disabled = true;
  loadGraphButton.textContent = "Loading...";

  try {
    graphAbortController = new AbortController();

    const [graph, turns] = await Promise.all([
      fetchGraph(graphAbortController.signal),
      fetchAnimationTurns(graphAbortController.signal),
    ]);

    animationTurns = turns;
    graphResources = createGraphResources(graph);

    graphLoaded = true;
    showUnusedGraph = true;
    updateUnusedButton();

    toggleUnusedButton.disabled =
      graphResources.unusedStationCount === 0 &&
      graphResources.unusedEdgeIndexCount === 0;

    setTurnControlsEnabled(true);
    setTurn(0);

    loadGraphButton.textContent = "Graph Loaded";
  } catch (error) {
    if (error.name !== "AbortError") {
      console.error(error);
    }
    cleanupGraph();
    loadGraphButton.textContent = "Load Graph";
  } finally {
    graphLoading = false;
    loadGraphButton.disabled = graphLoaded;
    graphAbortController = null;
  }
}

function updateUnusedButton() {
  toggleUnusedButton.textContent = showUnusedGraph?"Hide Unused":"Show Unused";
}

toggleUnusedButton.addEventListener("click", () =>{
  if(!graphResources) {
    return;
  }
  showUnusedGraph = !showUnusedGraph;
  updateUnusedButton();
  drawScene(currentTurn,0);
});

loadGraphButton.addEventListener("click", loadGraph);

function cleanupGraph() {
  stopPlayback();
  graphAbortController?.abort();
  graphAbortController = null;

  if (graphResources) {
    gl.deleteBuffer(graphResources.stationBuffer);
    gl.deleteBuffer(graphResources.edgeBuffer);
    gl.deleteVertexArray(graphResources.vertexArray);
    gl.deleteBuffer(graphResources.trainBuffer);
    gl.deleteVertexArray(graphResources.trainVertexArray);
    gl.deleteBuffer(graphResources.layerPlaneBuffer);
    gl.deleteVertexArray(graphResources.layerPlaneVertexArray);
    graphResources = null;
  }
  gl.bindVertexArray(null);
  gl.bindBuffer(gl.ARRAY_BUFFER, null);
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, null);
  gl.clear(gl.COLOR_BUFFER_BIT);

  graphLoaded = false;
  graphLoading = false;

 showUnusedGraph = true;
  updateUnusedButton();
  toggleUnusedButton.disabled = true;

  setTurn(0);
  updateUnusedButton();
  setTurnControlsEnabled(false);

  loadGraphButton.disabled = false;
  loadGraphButton.textContent = "Load Graph";
}

function animateNextTurn() {
  if (animationFrame !== null || currentTurn >= turnCount) {
    return;
  }
  const animatedTurn = currentTurn;
  const nextTurn = currentTurn + 1;
  const duration = 500;
  const startedAt = performance.now();

  function frame(now) {
    const progress = Math.min((now - startedAt) / duration, 1);

    drawScene(animatedTurn, progress);
    if (progress < 1) {
      animationFrame = requestAnimationFrame(frame);
      return;
    }

    animationFrame = null;
    currentTurn = nextTurn;
    animationSlider.value = currentTurn;
    turnDisplay.textContent = `Turn ${currentTurn} / ${turnCount}`;
    if (animationPlaying && currentTurn < turnCount) {
      animateNextTurn();
    } else if (currentTurn >= turnCount) {
      animationPlaying = false;
      playbackButton.textContent = "Play";
    }
  }
  animationFrame = requestAnimationFrame(frame);
}

let animationPlaying = false;

playbackButton.addEventListener("click", () => {
  if (animationPlaying) {
    stopPlayback();
  } else {
    startPlayback();
  }
});

function startPlayback() {
  if (!graphLoaded) {
    return;
  }
  if (currentTurn >= turnCount) {
    setTurn(0);
  }
  animationPlaying = true;
  playbackButton.textContent = "Stop";

  animateNextTurn();
}

function stopPlayback() {
  animationPlaying = false;
  playbackButton.textContent = "Play";
  if (animationFrame !== null) {
    cancelAnimationFrame(animationFrame);
    animationFrame = null;
  }
  drawScene(currentTurn);
}

function setTurnControlsEnabled(enabled) {
  animationSlider.disabled = !enabled;
  previousTurnButton.disabled = !enabled;
  nextTurnButton.disabled = !enabled;
  playbackButton.disabled = !enabled;
}

setTurnControlsEnabled(false);

canvas.addEventListener("pointermove", (event) => {
  if (!graphDragging) {
    return;
  }

  const dX = event.clientX - previousPointerX;
  const dY = event.clientY - previousPointerY;

  graphYaw += dX * rotationSensitivity;
  graphPitch += dY * rotationSensitivity;
  graphPitch = clamp(graphPitch, minimumPitch, maximumPitch);

  previousPointerX = event.clientX;
  previousPointerY = event.clientY;

  drawScene(currentTurn);
});

canvas.addEventListener("pointerdown", (event) => {
  graphDragging = true;
  previousPointerX = event.clientX;
  previousPointerY = event.clientY;
  canvas.setPointerCapture(event.pointerId);
});

canvas.addEventListener("pointerup", (event) => {
  graphDragging = false;
  canvas.releasePointerCapture(event.pointerId);
});

canvas.addEventListener("pointercancel", () => {
  graphDragging = false;
});

canvas.addEventListener(
  "wheel",
  (event) => {
    event.preventDefault();

    const zoomFactor = Math.exp(-event.deltaY * 0.001);
    graphZoom *= zoomFactor;
    graphZoom = clamp(graphZoom, 0.25, 2.5);

    drawScene(currentTurn);
  },
  { passive: false },
);
