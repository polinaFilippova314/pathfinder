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

  const float timeDepth = 0.5;
  uniform uint layerCount;

  uniform mat4 modelMatrix;
  uniform mat4 projectionMatrix;

  void main() {
    vec2 xy = (vec2(rawPosition.xy) - coordinateMin) / (coordinateMax-coordinateMin);
    xy = xy * 2.0-1.0;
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
  out vec4 outputColor;
  void main() {
  outputColor = vec4(0.15,0.65,1.0,1.0);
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

  const coordinateValueCount = header.getUint32(0, true);
  const edgeIndexCount = header.getUint32(4, true);
  const minX = header.getUint16(8, true);
  const minY = header.getUint16(10, true);
  const maxX = header.getUint16(12, true);
  const maxY = header.getUint16(14, true);
  const layerCount = header.getUint16(16, true);

  const stationOffset = 20;
  const coordinateByteLength = coordinateValueCount * 2;
  const stationCoordinates = new Uint16Array(
    buffer,
    stationOffset,
    coordinateValueCount,
  );

  const edgeOffset = stationOffset + coordinateByteLength;

  const edgeIndices = new Uint16Array(buffer, edgeOffset, edgeIndexCount);
  return {
    stationCoordinates,
    edgeIndices,
    minX,
    minY,
    maxX,
    maxY,
    layerCount,
  };
}

async function main() {
  const graph = await fetchGraph();
  const vertexArray = gl.createVertexArray();
  gl.bindVertexArray(vertexArray);

  const stationBuffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, stationBuffer);

  gl.bufferData(gl.ARRAY_BUFFER, graph.stationCoordinates, gl.STATIC_DRAW);

  gl.enableVertexAttribArray(0);
  gl.vertexAttribIPointer(0, 3, gl.UNSIGNED_SHORT, 0, 0);

  console.log(graph);
}

main().catch((error) => {
  console.error(error);
});
