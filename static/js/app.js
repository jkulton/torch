(function () {
    "use strict";

    // Search filter
    var searchInput = document.getElementById("search");
    if (searchInput) {
        searchInput.addEventListener("input", function () {
            var query = searchInput.value.trim().toLowerCase();
            filterApps(query);
            filterBookmarks(query);
        });
    }

    function filterApps(query) {
        var cards = document.querySelectorAll(".app-card");
        cards.forEach(function (card) {
            if (!query) {
                card.classList.remove("hidden");
                return;
            }
            var name = (card.getAttribute("data-name") || "").toLowerCase();
            var desc = (card.getAttribute("data-description") || "").toLowerCase();
            var matches = name.indexOf(query) !== -1 || desc.indexOf(query) !== -1;
            card.classList.toggle("hidden", !matches);
        });

        // Hide the apps container if all cards are hidden
        var appsContainer = document.getElementById("apps");
        if (appsContainer) {
            var visibleCards = appsContainer.querySelectorAll(".app-card:not(.hidden)");
            appsContainer.classList.toggle("hidden", query && visibleCards.length === 0);
        }
    }

    function filterBookmarks(query) {
        var categories = document.querySelectorAll(".bookmark-category");
        categories.forEach(function (cat) {
            var links = cat.querySelectorAll("a[data-name]");
            var anyVisible = false;

            links.forEach(function (link) {
                if (!query) {
                    link.parentElement.classList.remove("hidden");
                    anyVisible = true;
                    return;
                }
                var name = (link.getAttribute("data-name") || "").toLowerCase();
                var matches = name.indexOf(query) !== -1;
                link.parentElement.classList.toggle("hidden", !matches);
                if (matches) anyVisible = true;
            });

            cat.classList.toggle("hidden", query && !anyVisible);
        });

        // Hide bookmarks container if all categories hidden
        var bookmarksContainer = document.getElementById("bookmarks");
        if (bookmarksContainer) {
            var visibleCats = bookmarksContainer.querySelectorAll(".bookmark-category:not(.hidden)");
            bookmarksContainer.classList.toggle("hidden", query && visibleCats.length === 0);
        }
    }

})();
