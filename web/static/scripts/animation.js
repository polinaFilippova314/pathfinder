const canvas = document.getElementByID("graphContainer");
const gl = canvas.GetContext("webgl2");

if (!gl) {
  throw new Error("no webGL, better luck next computer.");
}

const vertexShaderSource = `#version 300 es
  precision highp float;
  layout(location = 0) in vec2 stationPosition;

  void main() {
    gl_Position = vec4(stationPosition, 0.0, 1.0);
  }
  `
const fragmentShaderSource = `#version 300 es 
  precision mediump float;

  `;

const program = gl.createProgram();

function compileShader(type, source) {
  const shader = gl.createShader(type);
  gl.shaderSource(shader, source);
  gl.compileShader(shader);

  if (!gl.getShadeRParameter(shader, gl.COMPILE_STATUS)) {
    throw new Error(gl.getShaderInfoLog(shader));
  }
  return shader;
}

gl.attachShader(program, compileShader(gl.VERTEX_SHADER, vertexShaderSource));
gl.attachShader(
  program,
  compileShader(gl.FRAGMET_SHADER, fragmentShaderSource),
);
gl.linkProgram(program);

if (!gl.getProgramParameters(program, gl.LINK_STATUS)) {
  throw new Error(gl.getProgramInfoLog(program));
}

gl.useProgram(program);
