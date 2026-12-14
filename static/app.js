(function () {
  "use strict";

  // "My Shelf" localStorage bookmarks
  var SAVED_STORAGE_KEY = "toolvane-saved";

  function loadSavedSlugs() {
    try {
      var raw = localStorage.getItem(SAVED_STORAGE_KEY);
      if (!raw) return new Set();
      var parsed = JSON.parse(raw);
      if (!Array.isArray(parsed)) return new Set();
      return new Set(parsed.filter(function (s) { return typeof s === "string" && s.length > 0; }));
    } catch (e) {
      return new Set();
    }
  }

  function persistSavedSlugs(set) {
    try {
      localStorage.setItem(SAVED_STORAGE_KEY, JSON.stringify(Array.from(set)));
    } catch (e) {
      // Ignore storage quota/private-mode errors
    }
  }

  function syncSavedUI() {
    var saved = loadSavedSlugs();
    var count = saved.size;

    ["saved-nav-count", "saved-mobile-count", "saved-filter-count"].forEach(function (id) {
      var el = document.getElementById(id);
      if (!el) return;
      el.textContent = String(count);
      el.classList.toggle("hidden", count === 0);
    });

    document.querySelectorAll("button[data-save-slug]").forEach(function (btn) {
      var slug = btn.getAttribute("data-save-slug") || "";
      var isSaved = saved.has(slug);
      btn.setAttribute("aria-pressed", isSaved ? "true" : "false");

      var icon = btn.querySelector("[data-save-icon]");
      var label = btn.querySelector("[data-save-label]");

      if (isSaved) {
        btn.classList.add("border-amber-300", "bg-amber-50", "text-amber-600", "dark:border-amber-500/50", "dark:bg-amber-500/15", "dark:text-amber-400");
        btn.classList.remove("border-slate-200", "text-slate-400", "dark:border-slate-700");
        if (icon) icon.setAttribute("fill", "currentColor");
        if (label) {
          if (!btn.getAttribute("data-original-save-label")) {
            btn.setAttribute("data-original-save-label", label.textContent || "Save");
          }
          label.textContent = "Saved";
        }
      } else {
        btn.classList.remove("border-amber-300", "bg-amber-50", "text-amber-600", "dark:border-amber-500/50", "dark:bg-amber-500/15", "dark:text-amber-400");
        btn.classList.add("border-slate-200", "dark:border-slate-700");
        if (!label) btn.classList.add("text-slate-400");
        if (icon) icon.setAttribute("fill", "none");
        if (label && btn.getAttribute("data-original-save-label")) {
          label.textContent = btn.getAttribute("data-original-save-label");
        }
      }
    });
  }

  function initSavedShelf(onToggleCallback) {
    syncSavedUI();
    document.addEventListener("click", function (event) {
      var btn = event.target && event.target.closest ? event.target.closest("button[data-save-slug]") : null;
      if (!btn) return;
      event.preventDefault();
      event.stopPropagation();

      var slug = btn.getAttribute("data-save-slug") || "";
      if (!slug) return;
      var saved = loadSavedSlugs();
      if (saved.has(slug)) {
        saved.delete(slug);
      } else {
        saved.add(slug);
      }
      persistSavedSlugs(saved);
      syncSavedUI();
      if (typeof onToggleCallback === "function") {
        onToggleCallback(saved);
      }
    });

    document.addEventListener("click", function (event) {
      var stackBtn = event.target && event.target.closest ? event.target.closest("button[data-save-stack]") : null;
      if (!stackBtn) return;
      event.preventDefault();

      var rawCSV = stackBtn.getAttribute("data-save-stack") || "";
      var slugs = rawCSV
        .split(",")
        .map(function (s) {
          return s.trim();
        })
        .filter(Boolean);
      if (!slugs.length) return;

      var saved = loadSavedSlugs();
      slugs.forEach(function (slug) {
        saved.add(slug);
      });
      persistSavedSlugs(saved);
      syncSavedUI();

      var label = stackBtn.querySelector("[data-stack-label]") || stackBtn;
      var orig = stackBtn.getAttribute("data-orig-label") || label.textContent;
      stackBtn.setAttribute("data-orig-label", orig);
      label.textContent = "Saved " + slugs.length + " Tools!";
      if (stackBtn._timer) clearTimeout(stackBtn._timer);
      stackBtn._timer = setTimeout(function () {
        label.textContent = orig;
      }, 2200);
    });
  }

  // Theme management
  function initThemeToggle() {
    var toggle = document.getElementById("theme-toggle");
    if (!toggle) return;

    var sunIcon = document.getElementById("theme-icon-sun");
    var moonIcon = document.getElementById("theme-icon-moon");

    function syncIcons() {
      var isDark = document.documentElement.classList.contains("dark");
      toggle.setAttribute("aria-pressed", isDark ? "true" : "false");
      if (sunIcon && moonIcon) {
        sunIcon.classList.toggle("hidden", !isDark);
        moonIcon.classList.toggle("hidden", isDark);
      }
    }

    syncIcons();

    toggle.addEventListener("click", function () {
      var isDark = document.documentElement.classList.toggle("dark");
      try {
        localStorage.setItem("toolvane-theme", isDark ? "dark" : "light");
      } catch (e) {
        // Ignore storage errors in restricted browsing contexts
      }
      syncIcons();
    });
  }

  // Copy-to-clipboard buttons (supports data-copy-target or data-copy-value)
  function fallbackCopy(text) {
    var area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "");
    area.style.position = "fixed";
    area.style.left = "-9999px";
    document.body.appendChild(area);
    area.select();
    var ok = false;
    try {
      ok = document.execCommand("copy");
    } catch (e) {
      ok = false;
    }
    document.body.removeChild(area);
    return ok;
  }

  function copyToClipboard(text, onSuccess) {
    if (!text) return;
    if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
      navigator.clipboard.writeText(text).then(
        function () {
          if (typeof onSuccess === "function") onSuccess();
        },
        function () {
          if (fallbackCopy(text) && typeof onSuccess === "function") onSuccess();
        }
      );
    } else if (fallbackCopy(text) && typeof onSuccess === "function") {
      onSuccess();
    }
  }

  function showCopiedFeedback(btn, tempText) {
    var label = btn.querySelector("[data-copy-label]") || btn;
    var original = btn.getAttribute("data-original-label") || label.textContent;
    btn.setAttribute("data-original-label", original);
    label.textContent = tempText || "Copied!";
    btn.classList.add("ring-2", "ring-emerald-500");

    if (btn._copyTimer) {
      clearTimeout(btn._copyTimer);
    }
    btn._copyTimer = setTimeout(function () {
      label.textContent = original;
      btn.classList.remove("ring-2", "ring-emerald-500");
    }, 2000);
  }

  function initCopyButtons() {
    var buttons = document.querySelectorAll("[data-copy-target], [data-copy-value]");
    if (!buttons.length) return;

    buttons.forEach(function (btn) {
      btn.addEventListener("click", function () {
        var text = btn.getAttribute("data-copy-value");
        if (!text) {
          var targetId = btn.getAttribute("data-copy-target");
          var target = targetId ? document.getElementById(targetId) : null;
          text = target ? target.textContent : "";
        }
        text = (text || "").trim();
        copyToClipboard(text, function () {
          showCopiedFeedback(btn, "Copied!");
        });
      });
    });
  }

  var catalogCache = null;
  var catalogPromise = null;
  function fetchSearchCatalog() {
    if (catalogCache) return Promise.resolve(catalogCache);
    if (catalogPromise) return catalogPromise;
    if (typeof window.fetch !== "function") return Promise.resolve([]);

    catalogPromise = fetch("/search-index.json")
      .then(function (res) {
        if (!res.ok) throw new Error("Failed to load search index");
        return res.json();
      })
      .then(function (entries) {
        if (!Array.isArray(entries)) return [];
        catalogCache = entries.map(function (entry) {
          entry._search = buildSearchHaystack(entry);
          return entry;
        });
        return catalogCache;
      })
      .catch(function () {
        catalogPromise = null;
        return [];
      });
    return catalogPromise;
  }

  function escapeHtml(str) {
    return String(str || "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function safeHttpUrl(raw) {
    var s = String(raw || "").trim();
    if (/^https?:\/\//i.test(s)) return s;
    return "#";
  }

  function safeRelPath(raw) {
    var s = String(raw || "").trim();
    if (s.charAt(0) === "/") return s;
    return "/";
  }

  function buildSearchHaystack(entry) {
    var tags = Array.isArray(entry.tags) ? entry.tags.join(" ") : "";
    return [
      entry.name || "",
      entry.tagline || "",
      entry.category || "",
      entry.domain || "",
      entry.pricing || "",
      tags,
    ]
      .join(" ")
      .toLowerCase();
  }

  function renderToolCard(entry) {
    var safeName = escapeHtml(entry.name);
    var safeDomain = escapeHtml(entry.domain);
    var safeTagline = escapeHtml(entry.tagline);
    var safeCategory = escapeHtml(entry.category);
    var safeCategorySlug = escapeHtml(entry.category_slug);
    var safePricing = escapeHtml(entry.pricing);
    var safeInitials = escapeHtml(entry.initials || "TV");
    var safeGradient = escapeHtml(entry.avatar_gradient || "from-indigo-600 to-cyan-500");
    var safePath = escapeHtml(safeRelPath(entry.path));
    var safeUrl = escapeHtml(safeHttpUrl(entry.url));
    var safeSlug = escapeHtml(entry.slug);
    var safeSubmitted = escapeHtml(entry.submitted_at || "");

    var fallbackBox =
      '<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br ' +
      safeGradient +
      ' text-xs font-extrabold text-white shadow-sm">' +
      safeInitials +
      "</div>";
    var avatarHtml = fallbackBox;
    if (entry.logo && /^https?:\/\//i.test(entry.logo)) {
      avatarHtml =
        '<img src="' +
        escapeHtml(entry.logo) +
        '" alt="' +
        safeName +
        ' logo" width="40" height="40" class="h-10 w-10 shrink-0 rounded-xl border border-slate-200 bg-white object-contain p-1 dark:border-slate-700 dark:bg-slate-800" loading="lazy" referrerpolicy="no-referrer" decoding="async" onerror="this.classList.add(\'hidden\');if(this.nextElementSibling)this.nextElementSibling.classList.remove(\'hidden\')">' +
        '<div class="hidden flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br ' +
        safeGradient +
        ' text-xs font-extrabold text-white shadow-sm">' +
        safeInitials +
        "</div>";
    }

    var badgeHtml = "";
    if (entry.stars && entry.stars > 0 && entry.stars_formatted) {
      badgeHtml =
        '<span title="GitHub Stars" class="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2 py-0.5 text-[11px] font-bold text-amber-800 dark:bg-amber-500/15 dark:text-amber-300">&#9733; ' +
        escapeHtml(entry.stars_formatted) +
        "</span>";
    } else if (entry.open_source) {
      badgeHtml =
        '<span class="rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-bold text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300">OSS</span>';
    }

    var saveBtnHtml =
      '<button type="button" data-save-slug="' +
      safeSlug +
      '" aria-pressed="false" aria-label="Save ' +
      safeName +
      ' to My Shelf" title="Save to My Shelf" class="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-slate-200 text-slate-400 transition hover:border-amber-300 hover:bg-amber-50 hover:text-amber-500 sm:h-8 sm:w-8 sm:rounded-lg dark:border-slate-700 dark:hover:border-amber-500/50 dark:hover:bg-amber-500/10">' +
      '<svg data-save-icon class="h-4 w-4 sm:h-3.5 sm:w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
      '<path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"/>' +
      "</svg></button>";

    var tagsHtml = "";
    if (Array.isArray(entry.tags)) {
      tagsHtml = entry.tags
        .map(function (t) {
          return (
            '<span class="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">#' +
            escapeHtml(t) +
            "</span>"
          );
        })
        .join("");
    }

    var verifiedHtml = "";
    if (entry.verified) {
      verifiedHtml =
        '<svg class="relative z-10 h-4 w-4 shrink-0 text-emerald-500" viewBox="0 0 20 20" fill="currentColor" aria-label="Verified" role="img">' +
        "<title>Verified on ToolVane</title>" +
        '<path fill-rule="evenodd" d="M16.403 12.652a3 3 0 000-5.304 3 3 0 00-3.75-3.751 3 3 0 00-5.305 0 3 3 0 00-3.751 3.75 3 3 0 000 5.305 3 3 0 003.75 3.751 3 3 0 005.305 0 3 3 0 003.751-3.75zm-2.546-4.46a.75.75 0 00-1.214-.883l-3.483 4.79-1.88-1.88a.75.75 0 10-1.06 1.061l2.5 2.5a.75.75 0 001.137-.089l4-5.5z" clip-rule="evenodd"/>' +
        "</svg>";
    }

    return (
      '<article data-slug="' +
      safeSlug +
      '" data-name="' +
      safeName +
      '" data-category="' +
      safeCategorySlug +
      '" data-pricing="' +
      safePricing +
      '" data-oss="' +
      (entry.open_source ? "true" : "false") +
      '" data-featured="' +
      (entry.featured ? "1" : "0") +
      '" data-submitted="' +
      safeSubmitted +
      '" class="group relative flex flex-col justify-between rounded-2xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] transition duration-200 hover:-translate-y-0.5 hover:border-indigo-300 hover:shadow-md dark:border-slate-800 dark:bg-slate-900 dark:hover:border-indigo-500/50">' +
      "<div>" +
      '<div class="flex items-start justify-between gap-3">' +
      '<div class="flex min-w-0 items-center gap-3">' +
      avatarHtml +
      '<div class="min-w-0">' +
      '<h3 class="flex items-center gap-1 text-base font-bold text-slate-900 transition-colors group-hover:text-indigo-600 dark:text-white dark:group-hover:text-indigo-400">' +
      '<a href="' +
      safePath +
      '" class="min-w-0 truncate after:absolute after:inset-0 focus:outline-none">' +
      safeName +
      "</a>" +
      verifiedHtml +
      "</h3>" +
      '<p class="truncate text-xs font-medium text-slate-500 dark:text-slate-400">' +
      safeDomain +
      "</p>" +
      "</div>" +
      "</div>" +
      '<div class="relative z-10 flex shrink-0 items-center gap-1">' +
      badgeHtml +
      saveBtnHtml +
      '<a href="' +
      safeUrl +
      '" target="_blank" rel="noopener noreferrer" aria-label="Visit ' +
      safeName +
      '" title="Visit ' +
      safeName +
      '" class="inline-flex h-9 w-9 items-center justify-center rounded-xl border border-slate-200 text-slate-400 transition hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-600 sm:h-8 sm:w-8 sm:rounded-lg dark:border-slate-700 dark:hover:border-indigo-500/50 dark:hover:bg-indigo-500/10 dark:hover:text-indigo-400">' +
      '<svg class="h-4 w-4 sm:h-3.5 sm:w-3.5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">' +
      '<path fill-rule="evenodd" d="M5.22 14.78a.75.75 0 001.06 0l7.22-7.22v5.69a.75.75 0 001.5 0v-7.5a.75.75 0 00-.75-.75h-7.5a.75.75 0 000 1.5h5.69l-7.22 7.22a.75.75 0 000 1.06z" clip-rule="evenodd"/>' +
      "</svg>" +
      "</a>" +
      "</div>" +
      "</div>" +
      '<p class="mt-3 line-clamp-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">' +
      safeTagline +
      "</p>" +
      '<div class="mt-4 flex flex-wrap gap-1.5">' +
      tagsHtml +
      "</div>" +
      "</div>" +
      '<div class="mt-5 flex items-center justify-between border-t border-slate-100 pt-3.5 text-xs dark:border-slate-800">' +
      '<a href="/category/' +
      safeCategorySlug +
      '/" class="relative z-10 font-semibold text-slate-600 hover:text-indigo-600 dark:text-slate-400 dark:hover:text-indigo-400">' +
      safeCategory +
      "</a>" +
      '<span class="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-semibold text-slate-600 dark:bg-slate-800 dark:text-slate-300">' +
      safePricing +
      "</span>" +
      "</div>" +
      "</article>"
    );
  }

  // Homepage instant search, multi-facet filtering, sorting & hybrid pagination
  function initDirectoryFilter() {
    var grid = document.getElementById("tools-grid");
    if (!grid) return;

    var categoriesSection = document.getElementById("categories");
    var searchInput = document.getElementById("search-input");
    var clearBtn = document.getElementById("search-clear");
    var pricingFilter = document.getElementById("pricing-filter");
    var ossFilter = document.getElementById("oss-filter");
    var verifiedFilter = document.getElementById("verified-filter");
    var savedFilter = document.getElementById("saved-filter");
    var shelfBanner = document.getElementById("shelf-banner");
    var shelfBannerTitle = document.getElementById("shelf-banner-title");
    var shelfBannerDesc = document.getElementById("shelf-banner-desc");
    var shareShelfBtn = document.getElementById("share-shelf-btn");
    var exportShelfMdBtn = document.getElementById("export-shelf-md-btn");
    var exportShelfJsonBtn = document.getElementById("export-shelf-json-btn");
    var importShelfBtn = document.getElementById("import-shelf-btn");
    var clearShelfBtn = document.getElementById("clear-shelf-btn");
    var sortSelect = document.getElementById("sort-select");
    var categoryButtons = document.querySelectorAll("button[data-category]");
    var featuredSection = document.getElementById("featured-section");
    var resultsCount = document.getElementById("results-count");
    var emptyState = document.getElementById("empty-state");
    var resetBtn = document.getElementById("reset-filters");
    var paginationNav = document.getElementById("pagination-nav");

    var perPage = parseInt(grid.getAttribute("data-per-page") || "18", 10) || 18;
    var totalCatalogCount = parseInt(grid.getAttribute("data-total-tools") || "0", 10);

    // Snapshot static server-rendered DOM for zero-cost restoration in default view
    var initialGridHTML = grid.innerHTML;
    var initialPaginationHTML = paginationNav ? paginationNav.innerHTML : "";
    var initialPaginationHidden = paginationNav ? paginationNav.classList.contains("hidden") : true;
    var initialResultsText = resultsCount ? resultsCount.textContent : "";

    // Seed fallback catalog from current page DOM until /search-index.json arrives
    var staticCards = Array.prototype.slice.call(grid.querySelectorAll("article[data-slug]"));
    if (!totalCatalogCount) totalCatalogCount = staticCards.length;

    var catalog = staticCards.map(function (card) {
      var slug = card.getAttribute("data-slug") || "";
      var catEl = card.querySelector('a[href^="/category/"]');
      var visitEl = card.querySelector('a[target="_blank"]');
      var domainEl = card.querySelector("p.truncate");
      var taglineEl = card.querySelector("p.line-clamp-2");
      var tagEls = Array.prototype.slice.call(card.querySelectorAll("span"));
      var tags = [];
      tagEls.forEach(function (el) {
        var txt = (el.textContent || "").trim();
        if (txt.charAt(0) === "#") tags.push(txt.slice(1));
      });
      var name = card.getAttribute("data-name") || "";
      return {
        name: name,
        slug: slug,
        url: visitEl ? visitEl.getAttribute("href") || "#" : "#",
        tagline: taglineEl ? (taglineEl.textContent || "").trim() : "",
        category: catEl ? (catEl.textContent || "").trim() : "",
        category_slug: card.getAttribute("data-category") || "",
        tags: tags,
        pricing: card.getAttribute("data-pricing") || "",
        open_source: card.getAttribute("data-oss") === "true",
        featured: card.getAttribute("data-featured") === "1",
        verified: card.getAttribute("data-verified") === "true",
        stars: parseInt(card.getAttribute("data-stars") || "0", 10) || 0,
        initials: name.slice(0, 2).toUpperCase(),
        avatar_gradient: "from-indigo-600 to-cyan-500",
        domain: domainEl ? (domainEl.textContent || "").trim() : "",
        path: "/tool/" + slug + "/",
        submitted_at: card.getAttribute("data-submitted") || "",
        _search: (card.getAttribute("data-search") || "").toLowerCase(),
      };
    });

    var state = {
      q: "",
      category: "all",
      pricing: "all",
      oss: false,
      verified: false,
      saved: false,
      shelf: [],
      sort: "newest",
      page: 1,
    };

    // Restore initial state from URL query parameters
    try {
      var params = new URLSearchParams(window.location.search);
      if (params.has("q")) {
        state.q = (params.get("q") || "").trim();
        if (searchInput) searchInput.value = state.q;
      }
      if (params.has("category")) {
        var catParam = (params.get("category") || "").trim().toLowerCase();
        if (catParam) state.category = catParam;
      }
      if (params.has("pricing")) {
        var pricingParam = (params.get("pricing") || "").trim();
        if (pricingParam) {
          state.pricing = pricingParam;
          if (pricingFilter) pricingFilter.value = pricingParam;
        }
      }
      if (params.get("oss") === "1" || params.get("oss") === "true") {
        state.oss = true;
      }
      if (params.get("verified") === "1" || params.get("verified") === "true") {
        state.verified = true;
      }
      if (params.get("saved") === "1" || params.get("saved") === "true" || window.location.hash === "#saved") {
        state.saved = true;
      }
      if (params.has("shelf")) {
        var rawShelf = (params.get("shelf") || "").split(",");
        var seenShelf = new Set();
        rawShelf.forEach(function (part) {
          var s = part.trim().toLowerCase();
          if (s && /^[a-z0-9-]+$/.test(s) && !seenShelf.has(s) && state.shelf.length < 50) {
            seenShelf.add(s);
            state.shelf.push(s);
          }
        });
      }
      if (params.has("sort")) {
        var sortParam = (params.get("sort") || "").trim();
        if (sortParam === "newest" || sortParam === "featured" || sortParam === "stars" || sortParam === "name") {
          state.sort = sortParam;
          if (sortSelect) sortSelect.value = sortParam;
        }
      }
      if (params.has("page")) {
        var pageParam = parseInt(params.get("page") || "1", 10);
        if (!isNaN(pageParam) && pageParam > 0) state.page = pageParam;
      }
    } catch (e) {
      // Ignore malformed URLs
    }

    function isDefaultView() {
      return (
        !state.q &&
        state.category === "all" &&
        state.pricing === "all" &&
        !state.oss &&
        !state.verified &&
        !state.saved &&
        state.shelf.length === 0 &&
        state.sort === "newest"
      );
    }

    // Hydrate full catalog search index asynchronously
    fetchSearchCatalog().then(function (entries) {
      if (!entries.length) return;
      catalog = entries;
      totalCatalogCount = catalog.length;
      if (!isDefaultView()) {
        applyFilters(false);
      }
    });

    function syncCategoryButtons() {
      categoryButtons.forEach(function (btn) {
        var cat = btn.getAttribute("data-category") || "all";
        var active = cat === state.category;
        btn.setAttribute("aria-pressed", active ? "true" : "false");
        if (active) {
          btn.classList.add(
            "bg-indigo-600",
            "text-white",
            "border-indigo-600",
            "dark:bg-indigo-500",
            "dark:border-indigo-500"
          );
          btn.classList.remove(
            "bg-white",
            "text-slate-700",
            "border-slate-200",
            "hover:border-indigo-300",
            "dark:bg-slate-900",
            "dark:text-slate-300",
            "dark:border-slate-700"
          );
        } else {
          btn.classList.remove(
            "bg-indigo-600",
            "text-white",
            "border-indigo-600",
            "dark:bg-indigo-500",
            "dark:border-indigo-500"
          );
          btn.classList.add(
            "bg-white",
            "text-slate-700",
            "border-slate-200",
            "hover:border-indigo-300",
            "dark:bg-slate-900",
            "dark:text-slate-300",
            "dark:border-slate-700"
          );
        }
      });
    }

    function syncOssButton() {
      if (!ossFilter) return;
      ossFilter.setAttribute("aria-pressed", state.oss ? "true" : "false");
      if (state.oss) {
        ossFilter.classList.add(
          "bg-emerald-600",
          "text-white",
          "border-emerald-600",
          "dark:bg-emerald-500",
          "dark:border-emerald-500"
        );
        ossFilter.classList.remove(
          "bg-white",
          "text-slate-700",
          "border-slate-200",
          "dark:bg-slate-900",
          "dark:text-slate-300",
          "dark:border-slate-700"
        );
      } else {
        ossFilter.classList.remove(
          "bg-emerald-600",
          "text-white",
          "border-emerald-600",
          "dark:bg-emerald-500",
          "dark:border-emerald-500"
        );
        ossFilter.classList.add(
          "bg-white",
          "text-slate-700",
          "border-slate-200",
          "dark:bg-slate-900",
          "dark:text-slate-300",
          "dark:border-slate-700"
        );
      }
    }

    function syncSavedButton() {
      if (!savedFilter) return;
      savedFilter.setAttribute("aria-pressed", state.saved ? "true" : "false");
      if (state.saved) {
        savedFilter.classList.add(
          "bg-amber-500",
          "text-white",
          "border-amber-500",
          "dark:bg-amber-500",
          "dark:border-amber-500"
        );
        savedFilter.classList.remove(
          "bg-white",
          "text-slate-700",
          "border-slate-200",
          "dark:bg-slate-900",
          "dark:text-slate-300",
          "dark:border-slate-700"
        );
      } else {
        savedFilter.classList.remove(
          "bg-amber-500",
          "text-white",
          "border-amber-500",
          "dark:bg-amber-500",
          "dark:border-amber-500"
        );
        savedFilter.classList.add(
          "bg-white",
          "text-slate-700",
          "border-slate-200",
          "dark:bg-slate-900",
          "dark:text-slate-300",
          "dark:border-slate-700"
        );
      }
    }

    function syncVerifiedButton() {
      if (!verifiedFilter) return;
      verifiedFilter.setAttribute("aria-pressed", state.verified ? "true" : "false");
      if (state.verified) {
        verifiedFilter.classList.add(
          "bg-sky-600",
          "text-white",
          "border-sky-600",
          "dark:bg-sky-500",
          "dark:border-sky-500"
        );
        verifiedFilter.classList.remove(
          "bg-white",
          "text-slate-700",
          "border-slate-200",
          "dark:bg-slate-900",
          "dark:text-slate-300",
          "dark:border-slate-700"
        );
      } else {
        verifiedFilter.classList.remove(
          "bg-sky-600",
          "text-white",
          "border-sky-600",
          "dark:bg-sky-500",
          "dark:border-sky-500"
        );
        verifiedFilter.classList.add(
          "bg-white",
          "text-slate-700",
          "border-slate-200",
          "dark:bg-slate-900",
          "dark:text-slate-300",
          "dark:border-slate-700"
        );
      }
    }

    function syncShelfBanner() {
      if (!shelfBanner) return;
      var savedSlugs = loadSavedSlugs();
      var isShared = state.shelf.length > 0;
      var isOwnSaved = state.saved;
      if (!isShared && !isOwnSaved) {
        shelfBanner.classList.add("hidden");
        return;
      }

      shelfBanner.classList.remove("hidden");
      var exportCount = isShared ? state.shelf.length : savedSlugs.size;
      if (exportShelfMdBtn) exportShelfMdBtn.classList.toggle("hidden", exportCount === 0);
      if (exportShelfJsonBtn) exportShelfJsonBtn.classList.toggle("hidden", exportCount === 0);
      if (isShared) {
        if (shelfBannerTitle) shelfBannerTitle.textContent = "Shared Tool Shelf (" + state.shelf.length + " tools)";
        if (shelfBannerDesc) shelfBannerDesc.textContent = "Viewing a curated collection shared via link.";
        if (importShelfBtn) importShelfBtn.classList.remove("hidden");
        if (shareShelfBtn) shareShelfBtn.classList.add("hidden");
      } else {
        var count = savedSlugs.size;
        if (shelfBannerTitle) shelfBannerTitle.textContent = "My Saved Shelf (" + count + " " + (count === 1 ? "tool" : "tools") + ")";
        if (shelfBannerDesc) {
          shelfBannerDesc.textContent =
            count > 0
              ? "Share a link to your curated shelf with friends or teammates."
              : "Bookmark any tool card using the Save icon to build a shareable shelf.";
        }
        if (importShelfBtn) importShelfBtn.classList.add("hidden");
        if (shareShelfBtn) shareShelfBtn.classList.toggle("hidden", count === 0);
      }
    }

    function renderClientPagination(totalItems, totalPages, currentPage) {
      if (!paginationNav) return;
      if (totalItems === 0 || totalPages <= 1) {
        paginationNav.innerHTML = "";
        paginationNav.classList.add("hidden");
        return;
      }

      var buttons = "";
      if (currentPage > 1) {
        buttons +=
          '<button type="button" data-client-page="' +
          (currentPage - 1) +
          '" class="inline-flex min-h-[40px] items-center gap-1 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:border-indigo-300 hover:text-indigo-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-indigo-500">&larr; Prev</button>';
      } else {
        buttons +=
          '<span aria-disabled="true" class="inline-flex min-h-[40px] cursor-not-allowed items-center gap-1 rounded-xl border border-slate-200/60 bg-slate-50 px-3.5 py-2 text-xs font-semibold text-slate-400 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-600">&larr; Prev</span>';
      }

      for (var p = 1; p <= totalPages; p++) {
        if (p === currentPage) {
          buttons +=
            '<span aria-current="page" class="inline-flex min-h-[40px] min-w-[40px] items-center justify-center rounded-xl bg-indigo-600 px-3 text-xs font-bold text-white shadow-sm dark:bg-indigo-500">' +
            p +
            "</span>";
        } else {
          buttons +=
            '<button type="button" data-client-page="' +
            p +
            '" class="inline-flex min-h-[40px] min-w-[40px] items-center justify-center rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-700 transition hover:border-indigo-300 hover:text-indigo-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-indigo-500">' +
            p +
            "</button>";
        }
      }

      if (currentPage < totalPages) {
        buttons +=
          '<button type="button" data-client-page="' +
          (currentPage + 1) +
          '" class="inline-flex min-h-[40px] items-center gap-1 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-semibold text-slate-700 transition hover:border-indigo-300 hover:text-indigo-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-indigo-500">Next &rarr;</button>';
      } else {
        buttons +=
          '<span aria-disabled="true" class="inline-flex min-h-[40px] cursor-not-allowed items-center gap-1 rounded-xl border border-slate-200/60 bg-slate-50 px-3.5 py-2 text-xs font-semibold text-slate-400 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-600">Next &rarr;</span>';
      }

      paginationNav.innerHTML =
        '<div class="flex flex-col items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-sm sm:flex-row dark:border-slate-800 dark:bg-slate-900">' +
        '<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">Page <span class="text-slate-900 dark:text-white">' +
        currentPage +
        '</span> of <span class="text-slate-900 dark:text-white">' +
        totalPages +
        "</span></p>" +
        '<div class="flex flex-wrap items-center justify-center gap-1.5">' +
        buttons +
        "</div>" +
        "</div>";
      paginationNav.classList.remove("hidden");

      paginationNav.querySelectorAll("button[data-client-page]").forEach(function (btn) {
        btn.addEventListener("click", function () {
          var nextPage = parseInt(btn.getAttribute("data-client-page") || "1", 10);
          if (!isNaN(nextPage) && nextPage > 0) {
            state.page = nextPage;
            applyFilters(true);
            if (categoriesSection && typeof categoriesSection.scrollIntoView === "function") {
              categoriesSection.scrollIntoView({ behavior: "smooth", block: "start" });
            }
          }
        });
      });
    }

    function syncUrl() {
      if (!window.history || typeof window.history.replaceState !== "function") return;
      var params = new URLSearchParams();
      if (state.q) params.set("q", state.q);
      if (state.category && state.category !== "all") params.set("category", state.category);
      if (state.pricing && state.pricing !== "all") params.set("pricing", state.pricing);
      if (state.oss) params.set("oss", "1");
      if (state.verified) params.set("verified", "1");
      if (state.saved) params.set("saved", "1");
      if (state.shelf.length > 0) params.set("shelf", state.shelf.join(","));
      if (state.sort && state.sort !== "newest") params.set("sort", state.sort);
      if (!isDefaultView() && state.page > 1) params.set("page", String(state.page));

      var query = params.toString();
      var nextUrl = window.location.pathname + (query ? "?" + query : "") + window.location.hash;
      window.history.replaceState(null, "", nextUrl);
    }

    function applyFilters(updateUrl) {
      var hasActiveFilter =
        Boolean(state.q) ||
        state.category !== "all" ||
        state.pricing !== "all" ||
        state.oss ||
        state.verified ||
        state.saved ||
        state.shelf.length > 0;

      if (isDefaultView()) {
        grid.innerHTML = initialGridHTML;
        grid.classList.remove("hidden");
        if (featuredSection) featuredSection.classList.remove("hidden");
        if (emptyState) emptyState.classList.add("hidden");
        if (clearBtn) clearBtn.classList.add("hidden");
        if (resultsCount) resultsCount.textContent = initialResultsText;
        if (paginationNav) {
          paginationNav.innerHTML = initialPaginationHTML;
          paginationNav.classList.toggle("hidden", initialPaginationHidden);
        }
        syncCategoryButtons();
        syncOssButton();
        syncVerifiedButton();
        syncSavedButton();
        syncShelfBanner();
        syncSavedUI();
        if (updateUrl) syncUrl();
        return;
      }

      var savedSlugs = state.saved ? loadSavedSlugs() : null;
      var shelfSet = state.shelf.length > 0 ? new Set(state.shelf) : null;
      var tokens = state.q
        .toLowerCase()
        .split(/\s+/)
        .filter(Boolean);

      var filtered = catalog.filter(function (entry) {
        if (state.category !== "all" && entry.category_slug !== state.category) return false;
        if (state.pricing !== "all" && entry.pricing !== state.pricing) return false;
        if (state.oss && !entry.open_source) return false;
        if (state.verified && !entry.verified) return false;
        if (state.saved && (!savedSlugs || !savedSlugs.has(entry.slug))) return false;
        if (shelfSet && !shelfSet.has(entry.slug)) return false;
        if (tokens.length > 0) {
          var haystack = entry._search || buildSearchHaystack(entry);
          for (var i = 0; i < tokens.length; i++) {
            if (haystack.indexOf(tokens[i]) === -1) return false;
          }
        }
        return true;
      });

      filtered.sort(function (a, b) {
        if (state.sort === "name") {
          return (a.name || "").toLowerCase().localeCompare((b.name || "").toLowerCase());
        }
        if (state.sort === "featured") {
          if (Boolean(a.featured) !== Boolean(b.featured)) {
            return b.featured ? 1 : -1;
          }
        }
        if (state.sort === "stars") {
          var sa = Number(a.stars) || 0;
          var sb = Number(b.stars) || 0;
          if (sa !== sb) return sb - sa;
        }
        if ((a.submitted_at || "") !== (b.submitted_at || "")) {
          return (b.submitted_at || "").localeCompare(a.submitted_at || "");
        }
        return (a.name || "").toLowerCase().localeCompare((b.name || "").toLowerCase());
      });

      var totalMatches = filtered.length;
      var totalPages = Math.max(1, Math.ceil(totalMatches / perPage));
      if (state.page > totalPages) state.page = totalPages;
      if (state.page < 1) state.page = 1;

      var startIdx = (state.page - 1) * perPage;
      var endIdx = Math.min(startIdx + perPage, totalMatches);
      var pageSlice = filtered.slice(startIdx, endIdx);

      if (pageSlice.length > 0) {
        grid.innerHTML = pageSlice.map(renderToolCard).join("");
        grid.classList.remove("hidden");
      } else {
        grid.innerHTML = "";
        grid.classList.add("hidden");
      }

      if (featuredSection) {
        featuredSection.classList.toggle("hidden", hasActiveFilter);
      }

      if (clearBtn) {
        clearBtn.classList.toggle("hidden", !state.q);
      }

      if (emptyState) {
        emptyState.classList.toggle("hidden", totalMatches > 0);
      }

      if (resultsCount) {
        if (totalMatches === 0) {
          resultsCount.textContent = "Showing 0 of " + totalCatalogCount + " tools";
        } else if (totalPages > 1) {
          resultsCount.textContent =
            "Showing " + (startIdx + 1) + "\u2013" + endIdx + " of " + totalMatches + (hasActiveFilter ? " matching tools" : " tools");
        } else if (hasActiveFilter) {
          resultsCount.textContent =
            "Showing " + totalMatches + " of " + totalCatalogCount + (totalCatalogCount === 1 ? " tool" : " tools");
        } else {
          resultsCount.textContent =
            "Showing all " + totalMatches + (totalMatches === 1 ? " tool" : " tools");
        }
      }

      renderClientPagination(totalMatches, totalPages, state.page);
      syncCategoryButtons();
      syncOssButton();
      syncVerifiedButton();
      syncSavedButton();
      syncShelfBanner();
      syncSavedUI();

      if (updateUrl) {
        syncUrl();
      }
    }

    function resetAll() {
      state.q = "";
      state.category = "all";
      state.pricing = "all";
      state.oss = false;
      state.verified = false;
      state.saved = false;
      state.shelf = [];
      state.sort = "newest";
      state.page = 1;
      if (searchInput) searchInput.value = "";
      if (pricingFilter) pricingFilter.value = "all";
      if (sortSelect) sortSelect.value = "newest";
      applyFilters(true);
    }

    if (searchInput) {
      searchInput.addEventListener("input", function () {
        state.q = searchInput.value.trim();
        state.page = 1;
        applyFilters(true);
      });
    }

    if (pricingFilter) {
      pricingFilter.addEventListener("change", function () {
        state.pricing = pricingFilter.value || "all";
        state.page = 1;
        applyFilters(true);
      });
    }

    if (sortSelect) {
      sortSelect.addEventListener("change", function () {
        state.sort = sortSelect.value || "newest";
        state.page = 1;
        applyFilters(true);
      });
    }

    if (clearBtn) {
      clearBtn.addEventListener("click", function () {
        state.q = "";
        state.page = 1;
        if (searchInput) {
          searchInput.value = "";
          searchInput.focus();
        }
        applyFilters(true);
      });
    }

    if (ossFilter) {
      ossFilter.addEventListener("click", function () {
        state.oss = !state.oss;
        state.page = 1;
        applyFilters(true);
      });
    }

    if (verifiedFilter) {
      verifiedFilter.addEventListener("click", function () {
        state.verified = !state.verified;
        state.page = 1;
        applyFilters(true);
      });
    }

    if (savedFilter) {
      savedFilter.addEventListener("click", function () {
        state.saved = !state.saved;
        state.shelf = [];
        state.page = 1;
        applyFilters(true);
      });
    }

    window.addEventListener("hashchange", function () {
      if (window.location.hash === "#saved") {
        state.saved = true;
        state.shelf = [];
        state.page = 1;
        applyFilters(false);
      }
    });

    if (shareShelfBtn) {
      shareShelfBtn.addEventListener("click", function () {
        var slugs = Array.from(loadSavedSlugs());
        if (!slugs.length) return;
        var shareUrl = window.location.origin + "/?shelf=" + encodeURIComponent(slugs.join(","));
        copyToClipboard(shareUrl, function () {
          var label = shareShelfBtn.querySelector("[data-share-label]") || shareShelfBtn;
          var orig = shareShelfBtn.getAttribute("data-orig-label") || label.textContent;
          shareShelfBtn.setAttribute("data-orig-label", orig);
          label.textContent = "Link Copied!";
          if (shareShelfBtn._timer) clearTimeout(shareShelfBtn._timer);
          shareShelfBtn._timer = setTimeout(function () {
            label.textContent = orig;
          }, 2000);
        });
      });
    }

    if (importShelfBtn) {
      importShelfBtn.addEventListener("click", function () {
        if (!state.shelf.length) return;
        var saved = loadSavedSlugs();
        state.shelf.forEach(function (slug) {
          saved.add(slug);
        });
        persistSavedSlugs(saved);
        state.shelf = [];
        state.saved = true;
        state.page = 1;
        syncSavedUI();
        applyFilters(true);
      });
    }

    function getActiveShelfEntries() {
      var slugList = state.shelf.length > 0 ? state.shelf.slice() : Array.from(loadSavedSlugs());
      if (!slugList.length) return Promise.resolve([]);
      return fetchSearchCatalog().then(function (entries) {
        var source = entries && entries.length ? entries : catalog;
        var bySlug = {};
        source.forEach(function (item) {
          bySlug[item.slug] = item;
        });
        return slugList
          .map(function (slug) {
            return bySlug[slug];
          })
          .filter(Boolean);
      });
    }

    if (exportShelfMdBtn) {
      exportShelfMdBtn.addEventListener("click", function () {
        getActiveShelfEntries().then(function (items) {
          if (!items.length) return;
          var lines = ["## My ToolVane Shelf", ""];
          items.forEach(function (item) {
            lines.push(
              "- **[" +
                item.name +
                "](" +
                item.url +
                ")** — " +
                item.tagline +
                " (`" +
                item.pricing +
                "`, " +
                item.category +
                ") — [ToolVane](" +
                window.location.origin +
                item.path +
                ")"
            );
          });
          copyToClipboard(lines.join("\n"), function () {
            var label = exportShelfMdBtn.querySelector("[data-export-md-label]") || exportShelfMdBtn;
            var orig = exportShelfMdBtn.getAttribute("data-orig-label") || label.textContent;
            exportShelfMdBtn.setAttribute("data-orig-label", orig);
            label.textContent = "Copied MD!";
            if (exportShelfMdBtn._timer) clearTimeout(exportShelfMdBtn._timer);
            exportShelfMdBtn._timer = setTimeout(function () {
              label.textContent = orig;
            }, 2000);
          });
        });
      });
    }

    if (exportShelfJsonBtn) {
      exportShelfJsonBtn.addEventListener("click", function () {
        getActiveShelfEntries().then(function (items) {
          if (!items.length) return;
          var payload = {
            source: window.location.origin,
            count: items.length,
            tools: items.map(function (item) {
              return {
                name: item.name,
                slug: item.slug,
                url: item.url,
                category: item.category,
                pricing: item.pricing,
                open_source: Boolean(item.open_source),
                tagline: item.tagline,
                toolvane_url: window.location.origin + item.path,
              };
            }),
          };
          copyToClipboard(JSON.stringify(payload, null, 2), function () {
            var label = exportShelfJsonBtn.querySelector("[data-export-json-label]") || exportShelfJsonBtn;
            var orig = exportShelfJsonBtn.getAttribute("data-orig-label") || label.textContent;
            exportShelfJsonBtn.setAttribute("data-orig-label", orig);
            label.textContent = "Copied JSON!";
            if (exportShelfJsonBtn._timer) clearTimeout(exportShelfJsonBtn._timer);
            exportShelfJsonBtn._timer = setTimeout(function () {
              label.textContent = orig;
            }, 2000);
          });
        });
      });
    }

    if (clearShelfBtn) {
      clearShelfBtn.addEventListener("click", function () {
        state.saved = false;
        state.shelf = [];
        state.page = 1;
        applyFilters(true);
      });
    }

    initSavedShelf(function () {
      if (state.saved) {
        applyFilters(false);
      } else {
        syncShelfBanner();
      }
    });

    categoryButtons.forEach(function (btn) {
      btn.addEventListener("click", function () {
        state.category = btn.getAttribute("data-category") || "all";
        state.page = 1;
        applyFilters(true);
      });
    });

    if (resetBtn) {
      resetBtn.addEventListener("click", resetAll);
    }

    document.addEventListener("keydown", function (event) {
      if (!searchInput) return;
      var cmdkModal = document.getElementById("cmdk-modal");
      if (cmdkModal && !cmdkModal.classList.contains("hidden")) return;
      var tag = event.target && event.target.tagName ? event.target.tagName.toLowerCase() : "";
      var isEditable =
        tag === "input" ||
        tag === "textarea" ||
        tag === "select" ||
        (event.target && event.target.isContentEditable);

      if (event.key === "/" && !isEditable && !event.metaKey && !event.ctrlKey && !event.altKey) {
        event.preventDefault();
        searchInput.focus();
      } else if (event.key === "Escape" && document.activeElement === searchInput) {
        if (state.q) {
          state.q = "";
          state.page = 1;
          searchInput.value = "";
          applyFilters(true);
        } else {
          searchInput.blur();
        }
      }
    });

    applyFilters(false);
  }

  // Category page instant search filter
  function initCategoryPageFilter() {
    var input = document.getElementById("category-search-input");
    var grid = document.getElementById("category-tools-grid");
    if (!input || !grid) return;

    var cards = Array.prototype.slice.call(grid.querySelectorAll("[data-search]"));
    var emptyState = document.getElementById("category-empty-state");
    var countEl = document.getElementById("category-results-count");
    var total = cards.length;

    input.addEventListener("input", function () {
      var tokens = input.value.trim().toLowerCase().split(/\s+/).filter(Boolean);
      var visible = 0;

      cards.forEach(function (card) {
        var haystack = (card.getAttribute("data-search") || "").toLowerCase();
        var match = true;
        for (var i = 0; i < tokens.length; i++) {
          if (haystack.indexOf(tokens[i]) === -1) {
            match = false;
            break;
          }
        }
        card.classList.toggle("hidden", !match);
        if (match) visible++;
      });

      if (emptyState) {
        emptyState.classList.toggle("hidden", visible > 0);
      }
      if (countEl) {
        countEl.textContent =
          "Showing " + visible + " of " + total + (total === 1 ? " tool" : " tools");
      }
    });
  }

  // Mobile navigation drawer
  function initMobileMenu() {
    var toggle = document.getElementById("mobile-menu-toggle");
    var menu = document.getElementById("mobile-menu");
    if (!toggle || !menu) return;

    var openIcon = document.getElementById("mobile-icon-open");
    var closeIcon = document.getElementById("mobile-icon-close");

    function setOpen(isOpen) {
      menu.classList.toggle("hidden", !isOpen);
      toggle.setAttribute("aria-expanded", isOpen ? "true" : "false");
      toggle.setAttribute("aria-label", isOpen ? "Close navigation menu" : "Open navigation menu");
      if (openIcon && closeIcon) {
        openIcon.classList.toggle("hidden", isOpen);
        closeIcon.classList.toggle("hidden", !isOpen);
      }
    }

    toggle.addEventListener("click", function (event) {
      event.stopPropagation();
      var isOpen = menu.classList.contains("hidden");
      setOpen(isOpen);
    });

    menu.querySelectorAll("a").forEach(function (link) {
      link.addEventListener("click", function () {
        setOpen(false);
      });
    });

    document.addEventListener("click", function (event) {
      if (!menu.classList.contains("hidden") && !menu.contains(event.target) && !toggle.contains(event.target)) {
        setOpen(false);
      }
    });

    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && !menu.classList.contains("hidden")) {
        setOpen(false);
        toggle.focus();
      }
    });

    window.addEventListener("resize", function () {
      if (window.innerWidth >= 1024 && !menu.classList.contains("hidden")) {
        setOpen(false);
      }
    });
  }

  // Interactive Dark / Light / Auto embeddable badge picker on tool detail pages
  function initBadgePicker() {
    var section = document.getElementById("badge-section");
    if (!section) return;

    var toolUrl = section.getAttribute("data-tool-url") || "";
    var baseUrl = (section.getAttribute("data-base-url") || "").replace(/\/+$/, "");
    var version = section.getAttribute("data-asset-version") || "";
    if (!toolUrl || !baseUrl) return;

    var buttons = Array.prototype.slice.call(section.querySelectorAll("[data-badge-theme]"));
    var lightPreview = document.getElementById("badge-preview-light-img");
    var darkPreview = document.getElementById("badge-preview-dark-img");
    var mdPre = document.getElementById("badge-markdown");
    var htmlPre = document.getElementById("badge-html");
    if (buttons.length === 0 || !mdPre || !htmlPre) return;

    var activeBtnClasses = ["bg-white", "font-bold", "text-slate-900", "shadow-sm", "dark:bg-slate-950", "dark:text-white"];
    var inactiveBtnClasses = ["font-semibold", "text-slate-600", "hover:text-slate-900", "dark:text-slate-300", "dark:hover:text-white"];

    var suffix = version ? "?v=" + encodeURIComponent(version) : "";
    var darkSrc = baseUrl + "/static/badge.svg";
    var lightSrc = baseUrl + "/static/badge-light.svg";

    function applyTheme(mode) {
      buttons.forEach(function (btn) {
        var isSelected = btn.getAttribute("data-badge-theme") === mode;
        btn.setAttribute("aria-pressed", isSelected ? "true" : "false");
        activeBtnClasses.forEach(function (c) {
          btn.classList.toggle(c, isSelected);
        });
        inactiveBtnClasses.forEach(function (c) {
          btn.classList.toggle(c, !isSelected);
        });
      });

      if (lightPreview) {
        lightPreview.src = (mode === "dark" ? "/static/badge.svg" : "/static/badge-light.svg") + suffix;
      }
      if (darkPreview) {
        darkPreview.src = (mode === "light" ? "/static/badge-light.svg" : "/static/badge.svg") + suffix;
      }

      if (mode === "light") {
        mdPre.textContent = "[![Featured on ToolVane](" + lightSrc + ")](" + toolUrl + ")";
        htmlPre.textContent =
          '<a href="' +
          toolUrl +
          '" target="_blank" rel="noopener noreferrer"><img src="' +
          lightSrc +
          '" alt="Featured on ToolVane" width="220" height="50" /></a>';
      } else if (mode === "auto") {
        var pictureSnippet =
          '<a href="' +
          toolUrl +
          '" target="_blank" rel="noopener noreferrer"><picture><source media="(prefers-color-scheme: dark)" srcset="' +
          darkSrc +
          '" /><img src="' +
          lightSrc +
          '" alt="Featured on ToolVane" width="220" height="50" /></picture></a>';
        mdPre.textContent = pictureSnippet;
        htmlPre.textContent = pictureSnippet;
      } else {
        mdPre.textContent = "[![Featured on ToolVane](" + darkSrc + ")](" + toolUrl + ")";
        htmlPre.textContent =
          '<a href="' +
          toolUrl +
          '" target="_blank" rel="noopener noreferrer"><img src="' +
          darkSrc +
          '" alt="Featured on ToolVane" width="220" height="50" /></a>';
      }
    }

    buttons.forEach(function (btn) {
      btn.addEventListener("click", function () {
        applyTheme(btn.getAttribute("data-badge-theme") || "dark");
      });
    });

    applyTheme("dark");
  }

  // Global Ctrl+K / Cmd+K Quick Search Command Palette
  function initCommandPalette() {
    var modal = document.getElementById("cmdk-modal");
    var backdrop = document.getElementById("cmdk-backdrop");
    var openBtn = document.getElementById("cmdk-open-btn");
    var closeBtn = document.getElementById("cmdk-close-btn");
    var input = document.getElementById("cmdk-input");
    var resultsEl = document.getElementById("cmdk-results");
    if (!modal || !input || !resultsEl) return;

    var activeIdx = 0;
    var lastTrigger = null;

    var quickActions = [
      { title: "All Tools Directory", subtitle: "Browse all curated tools", url: "/" },
      { title: "Open Source Tools", subtitle: "Browse all open-source software", url: "/open-source/" },
      { title: "Free Tools", subtitle: "Zero-cost & open-source picks", url: "/free/" },
      { title: "Curated Tool Stacks", subtitle: "Browse hand-picked tool bundles", url: "/stacks/" },
      { title: "Alternatives Directory", subtitle: "Replacements for paid software", url: "/alternatives/" },
      { title: "Compare Any 2 Tools", subtitle: "Interactive side-by-side matrix", url: "/compare/" },
      { title: "Browse Tags", subtitle: "Explore topic & stack tags", url: "/tags/" },
      { title: "Changelog", subtitle: "Latest tools added by date", url: "/changelog/" },
      { title: "Submit a Tool", subtitle: "Interactive JSON & PR generator", url: "/submit/" },
      { title: "Badges & Verification", subtitle: "Generate embeddable Verified badges", url: "/badges/" },
      { title: "About ToolVane", subtitle: "Mission, stats, and Git architecture", url: "/about/" },
      { title: "Contact & Support", subtitle: "Updates, removals, or feedback", url: "/contact/" },
      { title: "Top Open-Source Leaderboard", subtitle: "Most starred projects ranked by stars", url: "/top/" },
      { title: "Verified Tools", subtitle: "Tools with verified ToolVane backlinks", url: "/?verified=1" },
      { title: "My Saved Shelf", subtitle: "View bookmarked tools", url: "/#saved" },
    ];

    function setActive(index) {
      var links = Array.prototype.slice.call(resultsEl.querySelectorAll("a[data-cmdk-item]"));
      if (!links.length) {
        activeIdx = -1;
        return;
      }
      if (index < 0) index = links.length - 1;
      if (index >= links.length) index = 0;
      activeIdx = index;

      links.forEach(function (el, i) {
        var isActive = i === activeIdx;
        el.setAttribute("aria-selected", isActive ? "true" : "false");
        el.classList.toggle("bg-indigo-50", isActive);
        el.classList.toggle("dark:bg-indigo-500/15", isActive);
        if (isActive && typeof el.scrollIntoView === "function") {
          el.scrollIntoView({ block: "nearest" });
        }
      });
    }

    function renderResults(entries, query) {
      var tokens = (query || "").trim().toLowerCase().split(/\s+/).filter(Boolean);
      var html = "";

      if (!tokens.length) {
        html += '<p class="px-3 py-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">Quick Actions</p>';
        quickActions.forEach(function (act) {
          html +=
            '<a data-cmdk-item href="' +
            escapeHtml(act.url) +
            '" class="flex items-center justify-between rounded-xl px-3 py-2 text-sm transition hover:bg-indigo-50 dark:hover:bg-indigo-500/15">' +
            '<span class="font-semibold text-slate-900 dark:text-white">' +
            escapeHtml(act.title) +
            "</span>" +
            '<span class="text-xs text-slate-500 dark:text-slate-400">' +
            escapeHtml(act.subtitle) +
            "</span></a>";
        });
      }

      var matches = (entries || []).filter(function (entry) {
        if (!tokens.length) return true;
        var hay = entry._search || buildSearchHaystack(entry);
        for (var i = 0; i < tokens.length; i++) {
          if (hay.indexOf(tokens[i]) === -1) return false;
        }
        return true;
      });

      var limit = tokens.length ? 8 : 5;
      var shown = matches.slice(0, limit);
      if (shown.length) {
        html +=
          '<p class="px-3 pb-1 pt-2 text-[10px] font-bold uppercase tracking-wider text-slate-400">' +
          (tokens.length ? "Matching Tools" : "Popular Tools") +
          "</p>";
        shown.forEach(function (entry) {
          var verifiedTick = entry.verified
            ? '<span class="ml-1 text-emerald-500" title="Verified">&#10003;</span>'
            : "";
          var starsBadge =
            entry.stars && entry.stars_formatted
              ? '<span class="rounded-full bg-amber-50 px-2 py-0.5 text-[11px] font-bold text-amber-800 dark:bg-amber-500/15 dark:text-amber-300">&#9733; ' +
                escapeHtml(entry.stars_formatted) +
                "</span>"
              : "";
          html +=
            '<a data-cmdk-item href="' +
            escapeHtml(safeRelPath(entry.path)) +
            '" class="flex items-center justify-between gap-3 rounded-xl px-3 py-2 transition hover:bg-indigo-50 dark:hover:bg-indigo-500/15">' +
            '<div class="min-w-0">' +
            '<p class="truncate text-sm font-bold text-slate-900 dark:text-white">' +
            escapeHtml(entry.name) +
            verifiedTick +
            "</p>" +
            '<p class="truncate text-xs text-slate-500 dark:text-slate-400">' +
            escapeHtml(entry.category) +
            " &middot; " +
            escapeHtml(entry.pricing) +
            "</p></div>" +
            '<div class="flex shrink-0 items-center gap-1.5">' +
            starsBadge +
            '<span class="text-xs font-semibold text-slate-400">&rarr;</span>' +
            "</div></a>";
        });
      } else if (tokens.length) {
        html +=
          '<p class="px-3 py-6 text-center text-sm text-slate-500 dark:text-slate-400">No tools found matching &ldquo;' +
          escapeHtml(query) +
          "&rdquo;</p>";
      }

      resultsEl.innerHTML = html;
      setActive(0);
    }

    function openModal() {
      lastTrigger = document.activeElement;
      modal.classList.remove("hidden");
      input.value = "";
      renderResults(catalogCache || [], "");
      input.focus();
      fetchSearchCatalog().then(function (entries) {
        if (!modal.classList.contains("hidden")) {
          renderResults(entries, input.value);
        }
      });
    }

    function closeModal() {
      modal.classList.add("hidden");
      if (lastTrigger && typeof lastTrigger.focus === "function") {
        lastTrigger.focus();
      }
    }

    if (openBtn) {
      openBtn.addEventListener("click", openModal);
    }
    if (closeBtn) {
      closeBtn.addEventListener("click", closeModal);
    }
    if (backdrop) {
      backdrop.addEventListener("click", closeModal);
    }

    input.addEventListener("input", function () {
      renderResults(catalogCache || [], input.value);
    });

    input.addEventListener("keydown", function (event) {
      var links = resultsEl.querySelectorAll("a[data-cmdk-item]");
      if (event.key === "ArrowDown") {
        event.preventDefault();
        setActive(activeIdx + 1);
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        setActive(activeIdx - 1);
      } else if (event.key === "Enter" && links.length && activeIdx >= 0 && links[activeIdx]) {
        event.preventDefault();
        links[activeIdx].click();
      } else if (event.key === "Escape") {
        event.preventDefault();
        closeModal();
      }
    });

    document.addEventListener("keydown", function (event) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        if (modal.classList.contains("hidden")) {
          openModal();
        } else {
          closeModal();
        }
      } else if (event.key === "Escape" && !modal.classList.contains("hidden")) {
        event.preventDefault();
        closeModal();
      }
    });
  }

  function buildBadgeSnippets(baseUrl, slug, mode) {
    var cleanBase = (baseUrl || "https://vane.toolsaid.com").replace(/\/+$/, "");
    var cleanSlug = String(slug || "awesome-tool").trim() || "awesome-tool";
    var toolUrl = cleanBase + "/tool/" + cleanSlug + "/";
    var darkSrc = cleanBase + "/static/badge.svg";
    var lightSrc = cleanBase + "/static/badge-light.svg";

    if (mode === "light") {
      return {
        toolUrl: toolUrl,
        previewSrc: "/static/badge-light.svg",
        markdown: "[![Featured on ToolVane](" + lightSrc + ")](" + toolUrl + ")",
        html: '<a href="' + toolUrl + '" target="_blank" rel="noopener noreferrer"><img src="' + lightSrc + '" alt="Featured on ToolVane" width="220" height="50" /></a>',
      };
    }
    if (mode === "auto") {
      var pic =
        '<a href="' +
        toolUrl +
        '" target="_blank" rel="noopener noreferrer"><picture><source media="(prefers-color-scheme: dark)" srcset="' +
        darkSrc +
        '" /><img src="' +
        lightSrc +
        '" alt="Featured on ToolVane" width="220" height="50" /></picture></a>';
      return {
        toolUrl: toolUrl,
        previewSrc: "/static/badge.svg",
        markdown: pic,
        html: pic,
      };
    }
    return {
      toolUrl: toolUrl,
      previewSrc: "/static/badge.svg",
      markdown: "[![Featured on ToolVane](" + darkSrc + ")](" + toolUrl + ")",
      html: '<a href="' + toolUrl + '" target="_blank" rel="noopener noreferrer"><img src="' + darkSrc + '" alt="Featured on ToolVane" width="220" height="50" /></a>',
    };
  }

  // Interactive /submit/ JSON, Live Card Preview & Pre-Filled Issue/PR Builder
  function initSubmitBuilder() {
    var container = document.getElementById("submit-builder");
    if (!container) return;

    var repoUrl = (container.getAttribute("data-repo-url") || "https://github.com/raihaninfo/toolvane").replace(/\/+$/, "");
    var baseUrl = (container.getAttribute("data-base-url") || window.location.origin || "https://vane.toolsaid.com").replace(/\/+$/, "");
    var nameEl = document.getElementById("sf-name");
    var slugEl = document.getElementById("sf-slug");
    var urlEl = document.getElementById("sf-url");
    var taglineEl = document.getElementById("sf-tagline");
    var descEl = document.getElementById("sf-description");
    var catEl = document.getElementById("sf-category");
    var pricingEl = document.getElementById("sf-pricing");
    var ossEl = document.getElementById("sf-oss");
    var repoEl = document.getElementById("sf-repo");
    var tagsEl = document.getElementById("sf-tags");
    var altsEl = document.getElementById("sf-alts");
    var verifyEl = document.getElementById("sf-verify");
    var verifyPanel = document.getElementById("submit-verify-panel");
    var verifyToolUrl = document.getElementById("submit-tool-url");
    var verifyPreview = document.getElementById("submit-badge-preview");
    var verifyMd = document.getElementById("submit-badge-md");
    var verifyHtml = document.getElementById("submit-badge-html");
    var verifyThemeBtns = Array.prototype.slice.call(container.querySelectorAll("[data-submit-badge-theme]"));
    var verifyTheme = "dark";

    var previewEl = document.getElementById("submit-preview-card");
    var jsonOut = document.getElementById("submit-json-output");
    var statusEl = document.getElementById("submit-status");
    var issueLink = document.getElementById("submit-issue-link");
    var prLink = document.getElementById("submit-pr-link");

    var slugEditedManually = false;
    function toSlug(val) {
      return String(val || "")
        .toLowerCase()
        .trim()
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-+|-+$/g, "");
    }

    if (slugEl) {
      slugEl.addEventListener("input", function () {
        slugEditedManually = slugEl.value.trim().length > 0;
      });
    }
    if (nameEl && slugEl) {
      nameEl.addEventListener("input", function () {
        if (!slugEditedManually) {
          slugEl.value = toSlug(nameEl.value);
        }
      });
    }

    function updateBuilder() {
      var name = (nameEl ? nameEl.value : "").trim() || "Awesome Tool";
      var slug = toSlug(slugEl ? slugEl.value : "") || "awesome-tool";
      var siteUrl = (urlEl ? urlEl.value : "").trim() || "https://example.com";
      var tagline = (taglineEl ? taglineEl.value : "").trim() || "Fast, privacy-first utility built for developers.";
      var description = (descEl ? descEl.value : "").trim() || "Describe what the tool does and why developers love it.";
      var category = (catEl ? catEl.value : "") || "Developer Tools";
      var pricing = (pricingEl ? pricingEl.value : "") || "Open Source";
      var openSource = Boolean(ossEl && ossEl.checked);
      var repo = (repoEl ? repoEl.value : "").trim();
      var tags = (tagsEl ? tagsEl.value : "")
        .split(",")
        .map(function (t) {
          return t.trim();
        })
        .filter(Boolean)
        .slice(0, 6);
      if (!tags.length) tags = ["developer"];

      var alts = (altsEl ? altsEl.value : "")
        .split(",")
        .map(function (a) {
          return a.trim();
        })
        .filter(Boolean)
        .slice(0, 6);

      var today = new Date().toISOString().slice(0, 10);
      var payload = {
        name: name,
        slug: slug,
        url: siteUrl,
        tagline: tagline,
        description: description,
        category: category,
        pricing: pricing,
        open_source: openSource,
        repo_url: repo,
        tags: tags
      };
      if (alts.length) {
        payload.alternatives_to = alts;
      }
      payload.featured = false;
      payload.submitted_at = today;

      var jsonText = JSON.stringify(payload, null, 2);
      if (jsonOut) jsonOut.textContent = jsonText;

      var domain = "example.com";
      try {
        domain = new URL(siteUrl).hostname.replace(/^www\./, "");
      } catch (e) {}

      if (previewEl) {
        previewEl.innerHTML = renderToolCard({
          name: name,
          slug: slug,
          url: siteUrl,
          tagline: tagline,
          category: category,
          category_slug: toSlug(category),
          tags: tags,
          pricing: pricing,
          open_source: openSource,
          verified: Boolean(verifyEl && verifyEl.checked),
          domain: domain,
          path: "/tool/" + slug + "/",
          initials: name.slice(0, 2).toUpperCase(),
          avatar_gradient: "from-indigo-600 to-cyan-500",
          submitted_at: today
        });
      }

      if (verifyPanel) {
        var wantVerify = Boolean(verifyEl && verifyEl.checked);
        verifyPanel.classList.toggle("hidden", !wantVerify);
        var snippets = buildBadgeSnippets(baseUrl, slug, verifyTheme);
        if (verifyToolUrl) verifyToolUrl.textContent = snippets.toolUrl;
        if (verifyPreview) verifyPreview.src = snippets.previewSrc;
        if (verifyMd) verifyMd.textContent = snippets.markdown;
        if (verifyHtml) verifyHtml.textContent = snippets.html;
      }

      var rawName = (nameEl ? nameEl.value : "").trim();
      var rawSlug = (slugEl ? slugEl.value : "").trim();
      var rawUrl = (urlEl ? urlEl.value : "").trim();
      var rawTagline = (taglineEl ? taglineEl.value : "").trim();
      var rawDesc = (descEl ? descEl.value : "").trim();
      var rawTags = (tagsEl ? tagsEl.value : "").trim();

      var errs = [];
      if (!rawName) errs.push("name");
      if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(rawSlug)) errs.push("slug");
      if (!/^https:\/\/.+/.test(rawUrl)) errs.push("https:// URL");
      if (!rawTagline) errs.push("tagline");
      if (!rawDesc) errs.push("description");
      if (!rawTags) errs.push("tags");

      if (statusEl) {
        if (errs.length === 0) {
          statusEl.textContent = "Valid Schema — Ready";
          statusEl.className = "rounded-full bg-emerald-50 px-2.5 py-0.5 text-[11px] font-bold text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300";
        } else {
          statusEl.textContent = "Needs: " + errs.slice(0, 3).join(", ");
          statusEl.className = "rounded-full bg-amber-50 px-2.5 py-0.5 text-[11px] font-bold text-amber-800 dark:bg-amber-500/15 dark:text-amber-300";
        }
      }

      if (issueLink) {
        var iq = new URLSearchParams();
        iq.set("template", "submit-tool.yml");
        iq.set("title", "[Tool]: " + name);
        iq.set("name", name);
        iq.set("slug", slug);
        iq.set("url", siteUrl);
        iq.set("tagline", tagline);
        iq.set("description", description);
        iq.set("category", category);
        iq.set("pricing", pricing);
        iq.set("open_source", openSource ? "true" : "false");
        if (repo) iq.set("repo_url", repo);
        iq.set("tags", tags.join(", "));
        if (alts.length) iq.set("alternatives_to", alts.join(", "));
        iq.set(
          "verify_badge",
          verifyEl && verifyEl.checked
            ? "Yes — I added the ToolVane badge on my website or GitHub README"
            : "No — verify later"
        );
        issueLink.href = repoUrl + "/issues/new?" + iq.toString();
      }

      if (prLink) {
        var pq = new URLSearchParams();
        pq.set("filename", "data/tools/" + slug + ".json");
        pq.set("value", jsonText + "\n");
        prLink.href = repoUrl + "/new/main?" + pq.toString();
      }
    }

    verifyThemeBtns.forEach(function (btn) {
      btn.addEventListener("click", function () {
        verifyTheme = btn.getAttribute("data-submit-badge-theme") || "dark";
        verifyThemeBtns.forEach(function (b) {
          var active = b === btn;
          b.setAttribute("aria-pressed", active ? "true" : "false");
          b.className = active
            ? "rounded-lg bg-indigo-600 px-2.5 py-1 font-bold text-white"
            : "rounded-lg px-2.5 py-1 font-semibold text-slate-600 hover:text-slate-900 dark:text-slate-300";
        });
        updateBuilder();
      });
    });

    [nameEl, slugEl, urlEl, taglineEl, descEl, catEl, pricingEl, ossEl, repoEl, tagsEl, altsEl, verifyEl].forEach(function (el) {
      if (!el) return;
      el.addEventListener("input", updateBuilder);
      el.addEventListener("change", updateBuilder);
    });

    updateBuilder();
  }

  // Standalone Badge Generator on /badges/
  function initBadgesGenerator() {
    var root = document.getElementById("badges-generator");
    if (!root) return;

    var baseUrl = (root.getAttribute("data-base-url") || window.location.origin || "https://vane.toolsaid.com").replace(/\/+$/, "");
    var slugInput = document.getElementById("badge-slug-input");
    var previewLight = document.getElementById("badge-gen-preview-light");
    var previewDark = document.getElementById("badge-gen-preview-dark");
    var mdEl = document.getElementById("badge-gen-md");
    var htmlEl = document.getElementById("badge-gen-html");
    var themeBtns = Array.prototype.slice.call(root.querySelectorAll("[data-badge-gen-theme]"));
    var mode = "dark";

    function render() {
      var slug = String(slugInput ? slugInput.value : "bruno")
        .toLowerCase()
        .trim()
        .replace(/[^a-z0-9-]+/g, "-")
        .replace(/^-+|-+$/g, "") || "bruno";

      var snippets = buildBadgeSnippets(baseUrl, slug, mode);
      if (previewLight) {
        previewLight.src = mode === "light" ? "/static/badge-light.svg" : "/static/badge.svg";
      }
      if (previewDark) {
        previewDark.src = mode === "light" ? "/static/badge-light.svg" : "/static/badge.svg";
      }
      if (mdEl) mdEl.textContent = snippets.markdown;
      if (htmlEl) htmlEl.textContent = snippets.html;
    }

    themeBtns.forEach(function (btn) {
      btn.addEventListener("click", function () {
        mode = btn.getAttribute("data-badge-gen-theme") || "dark";
        themeBtns.forEach(function (b) {
          var active = b === btn;
          b.setAttribute("aria-pressed", active ? "true" : "false");
          b.className = active
            ? "rounded-lg bg-indigo-600 px-3 py-1.5 font-bold text-white"
            : "rounded-lg px-3 py-1.5 font-semibold text-slate-600 hover:text-slate-900 dark:text-slate-300";
        });
        render();
      });
    });

    if (slugInput) {
      slugInput.addEventListener("input", render);
    }

    render();
  }

  // Interactive "Compare Any 2 Tools" picker on /compare/
  function initComparePicker() {
    var root = document.getElementById("interactive-compare");
    if (!root) return;

    var selA = document.getElementById("compare-tool-a");
    var selB = document.getElementById("compare-tool-b");
    var swapBtn = document.getElementById("compare-swap-btn");
    var copyBtn = document.getElementById("compare-copy-url-btn");
    var resultEl = document.getElementById("compare-result");
    if (!selA || !selB || !resultEl) return;

    function renderMiniAvatar(entry) {
      var gradient = escapeHtml(entry.avatar_gradient || "from-indigo-600 to-cyan-500");
      var initials = escapeHtml(entry.initials || "TV");
      if (entry.logo && /^https?:\/\//i.test(entry.logo)) {
        return (
          '<img src="' +
          escapeHtml(entry.logo) +
          '" alt="' +
          escapeHtml(entry.name) +
          ' logo" width="36" height="36" class="h-9 w-9 shrink-0 rounded-lg border border-slate-200 bg-white object-contain p-1 dark:border-slate-700 dark:bg-slate-800" referrerpolicy="no-referrer" decoding="async" onerror="this.classList.add(\'hidden\');if(this.nextElementSibling)this.nextElementSibling.classList.remove(\'hidden\')">' +
          '<div class="hidden flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-gradient-to-br ' +
          gradient +
          ' text-xs font-extrabold text-white">' +
          initials +
          "</div>"
        );
      }
      return (
        '<div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-gradient-to-br ' +
        gradient +
        ' text-xs font-extrabold text-white">' +
        initials +
        "</div>"
      );
    }

    function formatHealth(entry) {
      if (entry.archived) return "Archived repo";
      if (entry.active_repo) return "Active" + (entry.pushed_at ? " (" + entry.pushed_at + ")" : "");
      if (entry.pushed_at) return "Updated " + entry.pushed_at;
      return "—";
    }

    function renderComparison(bySlug) {
      var a = bySlug[selA.value];
      var b = bySlug[selB.value];
      if (!a || !b) {
        resultEl.innerHTML = '<p class="p-6 text-center text-sm text-slate-500 dark:text-slate-400">Select two tools to compare.</p>';
        return;
      }

      if (window.history && typeof window.history.replaceState === "function") {
        var params = new URLSearchParams(window.location.search);
        params.set("a", a.slug);
        params.set("b", b.slug);
        window.history.replaceState(null, "", window.location.pathname + "?" + params.toString());
      }

      var rows = [
        {
          label: "Category",
          valA: '<a href="/category/' + escapeHtml(a.category_slug) + '/" class="font-semibold text-indigo-600 hover:underline dark:text-indigo-400">' + escapeHtml(a.category) + "</a>",
          valB: '<a href="/category/' + escapeHtml(b.category_slug) + '/" class="font-semibold text-indigo-600 hover:underline dark:text-indigo-400">' + escapeHtml(b.category) + "</a>",
        },
        { label: "Pricing", valA: escapeHtml(a.pricing), valB: escapeHtml(b.pricing) },
        { label: "Open Source", valA: a.open_source ? "Yes" : "No", valB: b.open_source ? "Yes" : "No" },
        {
          label: "GitHub Stars",
          valA: a.stars && a.stars_formatted ? "&#9733; " + escapeHtml(a.stars_formatted) : "—",
          valB: b.stars && b.stars_formatted ? "&#9733; " + escapeHtml(b.stars_formatted) : "—",
        },
        { label: "License", valA: escapeHtml(a.license || "—"), valB: escapeHtml(b.license || "—") },
        { label: "Repo Health", valA: escapeHtml(formatHealth(a)), valB: escapeHtml(formatHealth(b)) },
        {
          label: "Tags",
          valA: (a.tags || []).map(function (t) { return "#" + escapeHtml(t); }).join(" "),
          valB: (b.tags || []).map(function (t) { return "#" + escapeHtml(t); }).join(" "),
        },
      ];

      var tableHtml =
        '<div class="overflow-x-auto"><table class="w-full border-collapse text-left text-sm">' +
        '<thead><tr class="border-b border-slate-200 bg-slate-50 dark:border-slate-800 dark:bg-slate-950/60">' +
        '<th class="w-36 px-4 py-3 text-xs font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">Attribute</th>' +
        [a, b]
          .map(function (item) {
            return (
              '<th class="px-4 py-3"><div class="flex items-center justify-between gap-2"><div class="flex min-w-0 items-center gap-2.5">' +
              renderMiniAvatar(item) +
              '<div class="min-w-0"><a href="' +
              escapeHtml(safeRelPath(item.path)) +
              '" class="block truncate text-sm font-extrabold text-slate-900 hover:text-indigo-600 dark:text-white dark:hover:text-indigo-400">' +
              escapeHtml(item.name) +
              (item.verified ? ' <span class="text-emerald-500" title="Verified">&#10003;</span>' : "") +
              '</a><span class="block truncate text-xs font-medium text-slate-500 dark:text-slate-400">' +
              escapeHtml(item.domain) +
              '</span></div></div><a href="' +
              escapeHtml(safeHttpUrl(item.url)) +
              '" target="_blank" rel="noopener noreferrer" class="shrink-0 rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-semibold text-slate-700 hover:border-indigo-300 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200">Visit &nearr;</a></div>' +
              '<p class="mt-2 line-clamp-2 text-xs font-normal text-slate-600 dark:text-slate-300">' +
              escapeHtml(item.tagline) +
              "</p></th>"
            );
          })
          .join("") +
        "</tr></thead><tbody class=\"divide-y divide-slate-100 dark:divide-slate-800\">" +
        rows
          .map(function (r) {
            return (
              '<tr class="bg-white dark:bg-slate-900"><td class="px-4 py-3 text-xs font-bold text-slate-500 dark:text-slate-400">' +
              escapeHtml(r.label) +
              '</td><td class="px-4 py-3 text-sm font-medium text-slate-800 dark:text-slate-200">' +
              r.valA +
              '</td><td class="px-4 py-3 text-sm font-medium text-slate-800 dark:text-slate-200">' +
              r.valB +
              "</td></tr>"
            );
          })
          .join("") +
        "</tbody></table></div>";

      resultEl.innerHTML = tableHtml;
    }

    fetchSearchCatalog().then(function (entries) {
      if (!entries || entries.length < 2) {
        resultEl.innerHTML = '<p class="p-6 text-center text-sm text-slate-500 dark:text-slate-400">Could not load tool catalog.</p>';
        return;
      }

      var sorted = entries.slice().sort(function (a, b) {
        return (a.name || "").toLowerCase().localeCompare((b.name || "").toLowerCase());
      });
      var bySlug = {};
      sorted.forEach(function (item) {
        bySlug[item.slug] = item;
      });

      var optionsHtml = sorted
        .map(function (item) {
          return '<option value="' + escapeHtml(item.slug) + '">' + escapeHtml(item.name) + " (" + escapeHtml(item.category) + ")</option>";
        })
        .join("");

      selA.innerHTML = optionsHtml;
      selB.innerHTML = optionsHtml;

      var params = new URLSearchParams(window.location.search);
      var qA = (params.get("a") || "").trim().toLowerCase();
      var qB = (params.get("b") || "").trim().toLowerCase();
      selA.value = bySlug[qA] ? qA : bySlug["bruno"] ? "bruno" : sorted[0].slug;
      selB.value = bySlug[qB] ? qB : bySlug["hoppscotch"] ? "hoppscotch" : sorted[1].slug;

      selA.addEventListener("change", function () { renderComparison(bySlug); });
      selB.addEventListener("change", function () { renderComparison(bySlug); });

      if (swapBtn) {
        swapBtn.addEventListener("click", function () {
          var tmp = selA.value;
          selA.value = selB.value;
          selB.value = tmp;
          renderComparison(bySlug);
        });
      }

      if (copyBtn) {
        copyBtn.addEventListener("click", function () {
          copyToClipboard(window.location.href, function () {
            showCopiedFeedback(copyBtn, "Link Copied!");
          });
        });
      }

      renderComparison(bySlug);
    });
  }

  var booted = false;
  function boot() {
    if (booted) return;
    booted = true;
    initThemeToggle();
    initMobileMenu();
    initCopyButtons();
    initBadgePicker();
    initCommandPalette();
    initSubmitBuilder();
    initBadgesGenerator();
    initComparePicker();
    initDirectoryFilter();
    if (!document.getElementById("tools-grid")) {
      initSavedShelf(null);
    }
    initCategoryPageFilter();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
