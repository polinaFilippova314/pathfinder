const networkStations = JSON.parse(
  document.querySelector("#network-stations-data").textContent,
);

const network = document.querySelector("#network");
const start = document.querySelector("#start");
const end = document.querySelector("#end");

function fillStations() {
  const stations = networkStations[network.value] || [];

  start.replaceChildren();
  end.replaceChildren();

  for (const station of stations) {
    start.add(new Option(station, station));
    end.add(new Option(station, station));
  }

  start.selectedIndex = 0;
  end.selectedIndex = stations.length > 1 ? 1 : 0;
}

network.addEventListener("change", fillStations);
fillStations();
