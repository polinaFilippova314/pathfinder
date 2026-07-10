const networkStations = JSON.parse(
  document.querySelector("#network-stations-data").textContent,
);

const form = document.querySelector("form");
const network = document.querySelector("#network");
const start = document.querySelector("#start");
const end = document.querySelector("#end");
const trains = document.querySelector('input[name="trains"]');

const storageKey = "pathfinder-form";
const saved = JSON.parse(sessionStorage.getItem(storageKey) || "{}");

if ([...network.options].some((o) => o.value === saved.network)) {
  network.value = saved.network;
}

if (saved.trains) {
  trains.value = saved.trains;
}

function fillStations() {
  const stations = networkStations[network.value] || [];
  start.replaceChildren();
  end.replaceChildren();

  for (const station of stations) {
    start.add(new Option(station, station));
    end.add(new Option(station, station));
  }

  start.value = stations[0] || "";
  end.value = stations[1] || stations[0] || "";
}

fillStations();

if (saved.network === network.value) {
  if ([...start.options].some((o) => o.value === saved.start)) {
    start.value = saved.start;
  }
  if ([...end.options].some((o) => o.value === saved.end)) {
    end.value = saved.end;
  }
}

network.addEventListener("change", fillStations);

form.addEventListener("submit", (event) => {
  sessionStorage.setItem(
    storageKey,
    JSON.stringify({
      network: network.value,
      start: start.value,
      end: end.value,
      trains: trains.value,
      mode: event.submitter?.value,
    }),
  );
});
