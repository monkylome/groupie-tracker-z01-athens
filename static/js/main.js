const artistHero = document.querySelector(".artist-hero");
const detailOutput = document.querySelector("#detail-output");
const detailTitle = document.querySelector("#detail-title");
const tabButtons = document.querySelectorAll("[data-detail]");

function titleFor(detail) {
    if (detail === "locations") return "Locations";
    if (detail === "dates") return "Concert dates";
    return "Relations";
}

function listMarkup(items) {
    if (!items || items.length === 0) {
        return "<p class=\"empty-state\">No data found.</p>";
    }

    return `
        <ul class="detail-list">
            ${items.map((item) => `<li>${item}</li>`).join("")}
        </ul>
    `;
}

function relationsMarkup(relations) {
    const entries = Object.entries(relations || {});

    if (entries.length === 0) {
        return "<p class=\"empty-state\">No relations found.</p>";
    }

    return entries.map(([location, dates]) => `
        <div class="relation-row">
            <strong>${location}</strong>
            <span>${dates.join(", ")}</span>
        </div>
    `).join("");
}

async function loadDetail(detail) {
    const artistID = artistHero.dataset.artistId;

    detailTitle.textContent = titleFor(detail);
    detailOutput.innerHTML = "<p class=\"loading\">Loading concert data...</p>";

    try {
        const response = await fetch(`/artist/${artistID}/${detail}`);

        if (!response.ok) {
            throw new Error(`Request failed with status ${response.status}`);
        }

        const data = await response.json();
        detailOutput.innerHTML = detail === "relations" ? relationsMarkup(data) : listMarkup(data);
    } catch (error) {
        detailOutput.innerHTML = "<p class=\"error-text\">Could not load this artist data.</p>";
    }
}

if (artistHero && detailOutput) {
    tabButtons.forEach((button) => {
        button.addEventListener("click", () => {
            tabButtons.forEach((item) => item.classList.remove("active"));
            button.classList.add("active");
            loadDetail(button.dataset.detail);
        });
    });

    loadDetail("relations");
}
