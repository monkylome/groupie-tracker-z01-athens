document.querySelectorAll(".category-btn").forEach(function(btn) {
    btn.addEventListener("click", function() {
        var section = btn.dataset.section;

        // Reset all lists and show only the requested
        document.querySelectorAll(".section-list").forEach(function(list) {
            list.innerHTML = "";
        });

        // // Show ONLY the requested section without the others
        // document.querySelectorAll(".artist-section").forEach(function(item) {
        //     item.style.display = item.id === section ? "block" : "none";
        // });
        
        document.getElementById(section).scrollIntoView({ behavior: "smooth" });
        
        fetch("/artist/" + artistId + "/" + section)
            .then(function(response) {
                return response.json();
            })
            .then(function(data) {
                renderSection(section, data);
            });
    });
});


function renderSection(section, data) {
    var list = document.querySelector("#" + section + " .section-list");
    list.innerHTML = "";
    if (section === "relations") {
        Object.entries(data).forEach(function(entry) {
            var location = entry[0];
            var dates = entry[1];
            var li = document.createElement("li");
            li.textContent = formatLocation(location) + " → " + dates.join(", ");
            list.appendChild(li);
        });
        return;
    }

    data.forEach(function(item) {
        var li = document.createElement("li");
        li.textContent = section === "locations" ? formatLocation(item) : item.replace("*", "");
        list.appendChild(li);
    });
}

function formatLocation(raw) {
    var lastDash = raw.lastIndexOf("-");
    var city = raw.slice(0, lastDash).replace(/_/g, " ").replace(/-/g, " ");
    var country = raw.slice(lastDash + 1).replace(/_/g, " ");

    city = toTitleCase(city);
    country = country.length <= 3 ? country.toUpperCase() : toTitleCase(country);

    return city + " (" + country + ")";
}

function toTitleCase(str) {
    return str.replace(/\b\w/g, function(c) { return c.toUpperCase(); });
}

var scrollBtn = document.getElementById("scroll-top");

window.addEventListener("scroll", function() {
    if (window.scrollY > 300) {
        scrollBtn.classList.add("visible");
    } else {
        scrollBtn.classList.remove("visible");
    }
});

scrollBtn.addEventListener("click", function() {
    window.scrollTo({ top: 0, behavior: "smooth" });
});
