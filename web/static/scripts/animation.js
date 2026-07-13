const canvas = document.getElementById("graphContainer");
const gl = canvas.getContext("webgl2");

if (!gl) {
  throw new Error("no webGL, better luck next computer.");
}

gl.viewport(0, 0, canvas.width, canvas.height);
gl.clearColor(0.05, 0.05, 0.08, 1.0);
gl.clear(gl.COLOR_BUFFER_BIT);

const vertexShaderSource = `#version 300 es
  precision highp float;
  layout(location = 0) in uvec3 rawPosition;

  uniform vec2 coordinateMin;
  uniform vec2 coordinateMax;

  const float padding = 0.05;
  const float timeDepth = 0.5;
  uniform uint layerCount;

  uniform mat4 modelMatrix;
  uniform mat4 projectionMatrix;

  void main() {
   gl_PointSize = 12.0;
    vec2 xy = (vec2(rawPosition.xy) - coordinateMin) / (coordinateMax-coordinateMin);
    xy = xy * 2.0-1.0;
    xy *= 1.0 - 2.0 * padding;
    float z = 0.0;
    if (layerCount > 1u) {
    z = float(rawPosition.z) / float(layerCount -1u);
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
  if(dot(fromCenter,fromCenter) > 0.25) {
  discard;
  }
  outputColor = drawingColor;
  }
  }
  `;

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

async function fetchGraph() {
  const response = await fetch("/api/graph");

  if (!response.ok) {
    throw new Error("graph request failed: ${response.status}");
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

  const usedStationCount = usedStationValueCount / 3;
  const unusedStationCount = unusedStationValueCount / 3;
  const totalStationValueCount =
    usedStationValueCount + unusedStationValueCount;
  const totalEdgeIndexCount = usedEdgeIndexCount + unusedEdgeIndexCount;
  const usedEdgeCount = usedEdgeIndexCount / 2;
  const unusedEdgeCount = unusedEdgeIndexCount / 2;

  const usedStationOffset = 40;
  const unusedStationOffset = usedStationOffset + usedStationValueCount * 2;
  const usedEdgeOffset = unusedStationOffset + unusedStationValueCount * 2;
  const unusedEdgeOffset = usedEdgeOffset + usedEdgeIndexCount * 2;

  const usedStationCoords = new Uint16Array(
    buffer,
    usedStationOffset,
    usedStationValueCount,
  );
  const unusedStationCoords = new Uint16Array(
    buffer,
    unusedStationOffset,
    usedStationCount,
  );

  const usedEdgeIndices = new Uint16Array(
    buffer,
    usedEdgeOffset,
    usedEdgeCount,
  );
  const unusedEdgeIndices = new Uint16Array(
    buffer,
    unusedEdgeOffset,
    unusedEdgeCount,
  );

  const stationCoordinates = new Uint16Array(
    buffer,
    usedStationOffset,
    totalStationValueCount,
  );

  const edgeOffset = 40 + totalStationValueCount * 2;

  const edgeIndices = new Uint16Array(buffer, edgeOffset, totalEdgeIndexCount);

  return {
    edgeIndices,
    stationCoordinates,

    usedStationCoords,
    unusedStationCoords,

    usedEdgeIndices,
    unusedEdgeIndices,

    sMinX,
    sMinY,
    sMaxX,
    sMaxY,
    bMinX,
    bMinY,
    bMaxX,
    bMaxY,

    layerCount,
  };
}

async function main() {
  const graph = await fetchGraph();
  const vertexArray = gl.createVertexArray();

  console.log(graph.stationCoordinates);
  console.log(graph.edgeIndices);
  console.log({
    usedStationCount: graph.usedStationCount,
    unusedStationCount: graph.unusedStationCount,
    usedEdgeIndexCount: graph.usedEdgeIndexCount,
    unusedEdgeIndexCount: graph.unusedEdgeIndexCount,
  });

  gl.bindVertexArray(vertexArray);

  const stationBuffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, stationBuffer);

  gl.bufferData(gl.ARRAY_BUFFER, graph.stationCoordinates, gl.STATIC_DRAW);

  gl.enableVertexAttribArray(0);
  gl.vertexAttribIPointer(0, 3, gl.UNSIGNED_SHORT, 0, 0);

  const edgeBuffer = gl.createBuffer();

  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, edgeBuffer);
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, graph.edgeIndices, gl.STATIC_DRAW);

  const drawingStationsLocation = gl.getUniformLocation(
    program,
    "drawingStations",
  );
  const coordinateMinLocation = gl.getUniformLocation(program, "coordinateMin");
  const coordinateMaxLocation = gl.getUniformLocation(program, "coordinateMax");
  const layerCountLocation = gl.getUniformLocation(program, "layerCount");
  const modelMatrixLocation = gl.getUniformLocation(program, "modelMatrix");
  const projectionMatrixLocation = gl.getUniformLocation(
    program,
    "projectionMatrix",
  );

  gl.uniform2f(coordinateMinLocation, graph.bMinX, graph.bMinY);
  gl.uniform2f(coordinateMaxLocation, graph.bMaxX, graph.bMaxY);
  gl.uniform1ui(layerCountLocation, graph.layerCount);

  const identityMatrix = new Float32Array([
    1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1,
  ]);

  gl.uniformMatrix4fv(modelMatrixLocation, false, identityMatrix);
  gl.uniformMatrix4fv(projectionMatrixLocation, false, identityMatrix);

  gl.useProgram(program);
  gl.bindVertexArray(vertexArray);

  gl.uniform1i(drawingStationsLocation, 0);
  gl.drawElements(gl.LINES, graph.edgeIndices.length, gl.UNSIGNED_SHORT, 0);

  gl.uniform1i(drawingStationsLocation, 1);

  const stationCount = graph.stationCoordinates.length / 3;
  gl.drawArrays(gl.POINTS, 0, stationCount);
}

main().catch((error) => {
  console.error(error);
});
