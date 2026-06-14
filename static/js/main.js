document.querySelectorAll(".category-btn").forEach(function(btn) {
    btn.addEventListener("click", function() {
        var section = btn.dataset.section;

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

    if (section === "relations") {
        Object.entries(data).forEach(function(entry) {
            var location = entry[0];
            var dates = entry[1];
            var li = document.createElement("li");
            li.textContent = location + " → " + dates.join(", ");
            list.appendChild(li);
        });
        return;
    }

    data.forEach(function(item) {
        var li = document.createElement("li");
        li.textContent = item;
        list.appendChild(li);
    });
}
