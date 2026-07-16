const networkStations = JSON.parse(
  document.querySelector("#network-stations-data").textContent,
);

const form = document.querySelector("form");
const network = document.querySelector("#network");
const start = document.querySelector("#start");
const end = document.querySelector("#end");
const trains = document.querySelector('input[name="trains"]');

const startSuggestions = document.querySelector("#start-suggestions");
const endSuggestions = document.querySelector("#end-suggestions");
let exactStations = new Set();
let originalStations = new Map();

const storageKey = "pathfinder-form";
const saved = JSON.parse(sessionStorage.getItem(storageKey) || "{}");

if ([...network.options].some((o) => o.value === saved.network)) {
  network.value = saved.network;
}

if (saved.trains) {
  trains.value = saved.trains;
}

network.addEventListener("change", () => {
  rebuildStationLookup();
  start.value = "";
  end.value = "";

  start.setCustomValidity("");
  end.setCustomValidity("");
});

form.addEventListener("submit", (event) => {
  const startIsValid = validateStation(start);
  const endIsValid = validateStation(end);
  if (startIsValid && endIsValid && start.value === end.value) {
    end.setCustomValidity("Start and End cannot be same.");
  }

  if (!form.checkValidity()) {
    event.preventDefault();
    form.reportValidity();
    return;
  }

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

for (const input of [start, end]) {
  input.addEventListener("input", () => {
    input.setCustomValidity("");
  });
}

function findMatches(input) {
  const query = input.value.trim().toLowerCase();
  const stations = networkStations[network.value] || [];

  if (!query) {
    return [];
  }
  return stations.filter((name) => name.toLowerCase().includes(query));
}

function rebuildStationLookup() {
  const stations = networkStations[network.value] || [];

  exactStations = new Set(stations);
  originalStations = new Map();

  for (const name of stations) {
    const key = name.toLocaleLowerCase();
    if (originalStations.has(key)) {
      originalStations.set(key, null);
    } else {
      originalStations.set(key, name);
    }
  }
}

function hideSuggestions(container) {
  container.replaceChildren();
  container.hidden = true;
}

function updateSuggestions(input, container) {
  const query = input.value.trim();
  if (!query) {
    hideSuggestions(container);
    return;
  }
  const matches = findMatches(input);
  container.replaceChildren();
  container.hidden = false;

  if (matches.length > 50) {
    container.textContent = `too many matches - ${matches.length}`;
    return;
  }
  if (matches.length === 0) {
    container.textContent = "no matching stations";
    return;
  }

  for (const station of matches) {
    const suggestion = document.createElement("button");
    suggestion.type = "button";
    suggestion.className = "station-suggestion";
    suggestion.textContent = station;

    suggestion.addEventListener("click", () => {
      input.value = station;
      input.setCustomValidity("");
      hideSuggestions(container);
    });
    container.append(suggestion);
  }
}

start.addEventListener("input", () => {
  start.setCustomValidity("");
  updateSuggestions(start, startSuggestions);
});

end.addEventListener("input", () => {
  start.setCustomValidity("");
  updateSuggestions(end, endSuggestions);
});

network.addEventListener("change", () => {
  rebuildStationLookup();
  setDefaultStations();

  start.setCustomValidity("");
  end.setCustomValidity("");

  hideSuggestions(startSuggestions);
  hideSuggestions(endSuggestions);
});

rebuildStationLookup();
setDefaultStations();

if (saved.network === network.value) {
  const savedStart = resolveStation(saved.start || "");
  const savedEnd = resolveStation(saved.end || "");

  if (savedStart) {
    start.value = savedStart;
  }
  if (savedEnd) {
    end.value = savedEnd;
  }
}

function resolveStation(value) {
  const trimmed = value.trim();

  if (exactStations.has(trimmed)) {
    return trimmed;
  }
  return originalStations.get(trimmed.toLocaleLowerCase()) || null;
}

function validateStation(input) {
  const originalName = resolveStation(input.value);

  if (!originalName) {
    input.setCustomValidity("Choose a valid station from the suggestions.");
    return false;
  }

  input.value = originalName;
  input.setCustomValidity("");
  return true;
}

function setDefaultStations() {
  const stations = networkStations[network.value] || [];

  start.value = stations[0] || "";
  end.value = stations[1] || "";
}
