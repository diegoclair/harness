// The picture at any second, from that second alone: frames are drawn out of order.
function drawScenes(t) {
  const line = Object.entries(CLOCK.lines).findLast(([, said]) => t >= said.from);
  document.querySelector("main").textContent = line ? line[0] : "";
}
