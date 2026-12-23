(function () {
  if (window.__studioInspector) return;
  window.__studioInspector = true;

  var mode = "select";
  var actionPassthrough = false;
  var selected = null;
  var selectedList = [];
  var lastSelectedId = null;
  var hover = null;
  var uidSeq = 0;
  var elToUid = new WeakMap();
  var uidToEl = new Map();
  var overlay = null;
  var hoverBox = null;
  var bmMargin = null;
  var bmPadding = null;
  var bmContent = null;
  var selLayer = null;
  var labelEl = null;
  var dropBox = null;
  var toolbar = null;
  var contextMenu = null;
  var handles = { e: null, s: null, se: null };
  var dragCandidate = null;
  var dragging = null;
  var resizing = null;
  var editingEl = null;
  var editingOriginal = "";
  var showBoxModel = true;
  var lastTreeJson = "";
  var lastToolbarKey = "";

  var ICONS = {
    parent: "↑",
    edit: "✎",
    duplicate: "⧉",
    hide: "⊘",
    trash: "✕",
    move: "✥",
  };

  function post(type, payload) {
    try {
      var msg = Object.assign(
        { source: "studio-inspector", type: type },
        payload || {},
      );
      if (window.parent && window.parent !== window)
        window.parent.postMessage(msg, "*");
    } catch (e) {}
  }

  function respond(requestId, ok, data, error) {
    post("response", {
      requestId: requestId,
      ok: ok,
      data: data,
      error: error || "",
    });
  }

  function ensureUid(el) {
    if (!el || el.nodeType !== 1) return null;
    var u = elToUid.get(el);
    if (!u) {
      u = "u:" + ++uidSeq;
      elToUid.set(el, u);
      uidToEl.set(u, el);
    }
    return u;
  }

  function studioId(el) {
    if (!el || el.nodeType !== 1) return null;
    var sid = el.getAttribute && el.getAttribute("data-studio-id");
    if (sid) return sid;
    return ensureUid(el);
  }

  function resolve(id) {
    if (!id) return null;
    if (id.indexOf("u:") === 0) {
      var el = uidToEl.get(id);
      return el && el.isConnected ? el : null;
    }
    try {
      return document.querySelector(
        '[data-studio-id="' + String(id).replace(/"/g, '\\"') + '"]',
      );
    } catch (e) {
      return null;
    }
  }

  function isOwn(el) {
    return el && (el === overlay || (overlay && overlay.contains(el)));
  }

  function tagOf(el) {
    return el && el.tagName ? el.tagName.toLowerCase() : "";
  }

  function shortLabel(el) {
    var s = tagOf(el);
    if (el.id) s += "#" + el.id;
    else if (el.classList && el.classList.length) s += "." + el.classList[0];
    return s;
  }

  function rectOf(el) {
    var r = el.getBoundingClientRect();
    return { x: r.left, y: r.top, width: r.width, height: r.height };
  }

  function computedSubset(el) {
    var cs = getComputedStyle(el);
    var keys = [
      "display",
      "position",
      "width",
      "height",
      "color",
      "backgroundColor",
      "fontSize",
      "fontWeight",
      "fontFamily",
      "lineHeight",
      "textAlign",
      "marginTop",
      "marginRight",
      "marginBottom",
      "marginLeft",
      "paddingTop",
      "paddingRight",
      "paddingBottom",
      "paddingLeft",
      "borderTopWidth",
      "borderTopStyle",
      "borderTopColor",
      "borderRadius",
      "gap",
      "flexDirection",
      "flexWrap",
      "alignItems",
      "justifyContent",
      "opacity",
      "boxShadow",
      "overflow",
      "zIndex",
      "cursor",
    ];
    var out = {};
    for (var i = 0; i < keys.length; i++) out[keys[i]] = cs[keys[i]];
    return out;
  }

  function collectInfo(el) {
    var attrs = {};
    if (el.attributes) {
      for (var i = 0; i < el.attributes.length; i++) {
        var a = el.attributes[i];
        if (a.name === "data-studio-id") continue;
        attrs[a.name] = a.value;
      }
    }
    var path = [];
    var p = el;
    while (p && p.nodeType === 1) {
      path.unshift({ id: studioId(p), tag: tagOf(p) });
      p = p.parentElement;
    }
    var hasElemChildren = !!(el.children && el.children.length);
    var ownText = "";
    for (var c = el.firstChild; c; c = c.nextSibling) {
      if (c.nodeType === 3) ownText += c.nodeValue;
    }
    return {
      id: studioId(el),
      tag: tagOf(el),
      attrs: attrs,
      classes: el.classList ? Array.prototype.slice.call(el.classList) : [],
      text: (el.textContent || "").trim().slice(0, 2000),
      ownText: ownText.trim(),
      inlineStyle: el.getAttribute("style") || "",
      rect: rectOf(el),
      styles: computedSubset(el),
      parentId: el.parentElement ? studioId(el.parentElement) : null,
      path: path,
      hasElementChildren: hasElemChildren,
      childCount: el.children ? el.children.length : 0,
      hidden: !!(el.hidden || el.hasAttribute("hidden")),
      isVoid:
        [
          "img",
          "input",
          "br",
          "hr",
          "meta",
          "link",
          "source",
          "area",
          "base",
          "col",
          "embed",
          "param",
          "track",
          "wbr",
        ].indexOf(tagOf(el)) >= 0,
    };
  }

  function buildTree(el, depth, budget) {
    if (!el || depth > 14 || budget.count > 900) return null;
    if (["script", "style", "noscript"].indexOf(tagOf(el)) >= 0) return null;
    budget.count++;
    var node = {
      id: studioId(el),
      tag: tagOf(el),
      label: shortLabel(el),
      children: [],
    };
    if (el.hidden || el.hasAttribute("hidden")) node.hidden = true;
    if (!el.children || !el.children.length) {
      var t = (el.textContent || "").trim().replace(/\s+/g, " ");
      if (t) node.text = t.slice(0, 60);
    }
    if (el.children) {
      for (var i = 0; i < el.children.length; i++) {
        var ch = buildTree(el.children[i], depth + 1, budget);
        if (ch) node.children.push(ch);
      }
    }
    return node;
  }

  function sendTree(force) {
    var body = document.body;
    if (!body) return;
    var tree = buildTree(body, 0, { count: 0 });
    var json = JSON.stringify(tree);
    if (!force && json === lastTreeJson) return;
    lastTreeJson = json;
    post("tree", { tree: tree });
  }

  function connectedSelected() {
    selectedList = selectedList.filter(function (el) {
      return el && el.isConnected;
    });
    if (selected && !selected.isConnected)
      selected = selectedList[selectedList.length - 1] || null;
    if (!selected && selectedList.length)
      selected = selectedList[selectedList.length - 1];
    if (selected && selectedList.indexOf(selected) < 0)
      selectedList.push(selected);
  }

  function sendSelected(user) {
    connectedSelected();
    if (!selected) {
      selectedList = [];
      return;
    }
    var ids = selectedList.map(function (el) {
      return studioId(el);
    });
    post("selectedMulti", { ids: ids });
    post("selected", { element: collectInfo(selected), user: !!user });
  }

  // ---- overlay ----

  function mkBox(css) {
    var d = document.createElement("div");
    d.style.cssText =
      "position:fixed;pointer-events:none;display:none;box-sizing:border-box;" +
      css;
    return d;
  }

  function ensureOverlay() {
    if (overlay) return;
    overlay = document.createElement("div");
    overlay.setAttribute("data-studio-overlay", "1");
    overlay.style.cssText =
      "position:fixed;inset:0;pointer-events:none;z-index:2147483646;";
    bmMargin = mkBox(
      "background:rgba(246,178,107,0.22);border:1px solid rgba(246,178,107,0.55);",
    );
    hoverBox = mkBox(
      "border:1px dashed #60a5fa;background:rgba(96,165,250,0.10);",
    );
    bmPadding = mkBox(
      "background:rgba(147,196,125,0.28);border:1px solid rgba(147,196,125,0.55);",
    );
    bmContent = mkBox(
      "background:rgba(111,168,220,0.32);border:1px solid rgba(111,168,220,0.6);",
    );
    selLayer = document.createElement("div");
    selLayer.style.cssText = "position:fixed;inset:0;pointer-events:none;";
    dropBox = mkBox(
      "border:2px solid #f59e0b;background:rgba(245,158,11,0.18);z-index:5;",
    );
    labelEl = document.createElement("div");
    labelEl.style.cssText =
      "position:fixed;pointer-events:none;background:#2563eb;color:#fff;font:11px/16px Consolas,monospace;padding:1px 6px;border-radius:3px;display:none;white-space:nowrap;z-index:6;";

    toolbar = document.createElement("div");
    toolbar.setAttribute("data-studio-toolbar", "1");
    toolbar.style.cssText =
      "position:fixed;display:none;align-items:center;gap:1px;padding:2px;background:#14171c;border:1px solid #3b4250;border-radius:6px;box-shadow:0 4px 14px rgba(0,0,0,.45);pointer-events:auto;z-index:8;";
    var btns = [
      ["parent", "Выбрать родителя"],
      ["edit", "Редактировать текст (двойной клик)"],
      ["duplicate", "Дублировать"],
      ["hide", "Скрыть элемент"],
      ["trash", "Удалить"],
      ["move", "Переместить: тяните элемент мышью"],
    ];
    btns.forEach(function (b) {
      var btn = document.createElement("button");
      btn.type = "button";
      btn.setAttribute("data-act", b[0]);
      btn.title = b[1];
      btn.textContent = ICONS[b[0]];
      btn.style.cssText =
        "width:24px;height:24px;display:inline-flex;align-items:center;justify-content:center;border:none;border-radius:4px;background:transparent;color:#c7cfdb;font:14px/1 'Segoe UI Symbol',Consolas,monospace;cursor:pointer;padding:0;";
      if (b[0] === "trash") btn.style.color = "#f0616d";
      if (b[0] === "move") {
        btn.style.cursor = "grab";
        btn.addEventListener("mousedown", function (ev) {
          startMoveFromHandle(ev);
        });
      } else {
        btn.addEventListener("mousedown", function (ev) {
          ev.preventDefault();
          ev.stopPropagation();
        });
        btn.addEventListener("click", function (ev) {
          ev.preventDefault();
          ev.stopPropagation();
          handleToolbarAction(b[0]);
        });
      }
      btn.addEventListener("mouseenter", function () {
        btn.style.background = "#262c36";
      });
      btn.addEventListener("mouseleave", function () {
        btn.style.background = "transparent";
      });
      toolbar.appendChild(btn);
    });

    ["e", "s", "se"].forEach(function (dir) {
      var h = document.createElement("div");
      h.setAttribute("data-handle", dir);
      var cursor =
        dir === "e" ? "ew-resize" : dir === "s" ? "ns-resize" : "nwse-resize";
      var size = dir === "se" ? 10 : 8;
      h.style.cssText =
        "position:fixed;display:none;width:" +
        size +
        "px;height:" +
        size +
        "px;background:#fff;border:1px solid #2563eb;border-radius:2px;pointer-events:auto;cursor:" +
        cursor +
        ";z-index:9;box-shadow:0 1px 3px rgba(0,0,0,.4);";
      h.addEventListener("mousedown", function (ev) {
        startResize(ev, dir);
      });
      handles[dir] = h;
      overlay.appendChild(h);
    });

    overlay.appendChild(bmMargin);
    overlay.appendChild(hoverBox);
    overlay.appendChild(bmPadding);
    overlay.appendChild(bmContent);
    overlay.appendChild(selLayer);
    overlay.appendChild(dropBox);
    overlay.appendChild(labelEl);
    overlay.appendChild(toolbar);
    (document.body || document.documentElement).appendChild(overlay);
  }

  function place(box, el) {
    if (!box) return;
    if (!el || !el.isConnected) {
      box.style.display = "none";
      return;
    }
    var r = el.getBoundingClientRect();
    box.style.display = "block";
    box.style.left = r.left + "px";
    box.style.top = r.top + "px";
    box.style.width = Math.max(0, r.width) + "px";
    box.style.height = Math.max(0, r.height) + "px";
  }

  function hideBoxModel() {
    if (bmMargin) bmMargin.style.display = "none";
    if (bmPadding) bmPadding.style.display = "none";
    if (bmContent) bmContent.style.display = "none";
  }

  function px(v) {
    var n = parseFloat(v);
    return isFinite(n) ? n : 0;
  }

  function showBoxModelFor(el) {
    if (!el || !el.isConnected) {
      hideBoxModel();
      return;
    }
    var r = el.getBoundingClientRect();
    var cs = getComputedStyle(el);
    var mt = px(cs.marginTop),
      mr = px(cs.marginRight),
      mb = px(cs.marginBottom),
      ml = px(cs.marginLeft);
    var bt = px(cs.borderTopWidth),
      br = px(cs.borderRightWidth),
      bb = px(cs.borderBottomWidth),
      bl = px(cs.borderLeftWidth);
    var pt = px(cs.paddingTop),
      pr = px(cs.paddingRight),
      pb = px(cs.paddingBottom),
      pl = px(cs.paddingLeft);
    function set(box, l, t, w, h) {
      box.style.display = "block";
      box.style.left = l + "px";
      box.style.top = t + "px";
      box.style.width = Math.max(0, w) + "px";
      box.style.height = Math.max(0, h) + "px";
    }
    set(
      bmMargin,
      r.left - ml,
      r.top - mt,
      r.width + ml + mr,
      r.height + mt + mb,
    );
    set(hoverBox, r.left, r.top, r.width, r.height);
    set(
      bmPadding,
      r.left + bl,
      r.top + bt,
      r.width - bl - br,
      r.height - bt - bb,
    );
    set(
      bmContent,
      r.left + bl + pl,
      r.top + bt + pt,
      r.width - bl - br - pl - pr,
      r.height - bt - bb - pt - pb,
    );
  }

  function ensureSelBoxes() {
    while (selLayer.children.length < selectedList.length) {
      var d = document.createElement("div");
      d.style.cssText =
        "position:fixed;pointer-events:none;box-sizing:border-box;display:none;border-radius:2px;";
      selLayer.appendChild(d);
    }
  }

  function refreshBoxes() {
    if (!overlay) return;
    if (mode !== "select") {
      [
        bmMargin,
        hoverBox,
        bmPadding,
        bmContent,
        labelEl,
        dropBox,
        toolbar,
        handles.e,
        handles.s,
        handles.se,
      ].forEach(function (b) {
        if (b) b.style.display = "none";
      });
      for (var i = 0; i < selLayer.children.length; i++)
        selLayer.children[i].style.display = "none";
      hideContextMenu();
      return;
    }
    connectedSelected();

    // hover box-model
    var hoverTarget =
      hover &&
      hover.isConnected &&
      !isOwn(hover) &&
      hover !== selected &&
      !dragging &&
      !resizing &&
      !editingEl
        ? hover
        : null;
    if (hoverTarget && showBoxModel) {
      showBoxModelFor(hoverTarget);
    } else {
      hideBoxModel();
      place(hoverBox, hoverTarget);
    }

    // selection boxes
    ensureSelBoxes();
    for (var k = 0; k < selLayer.children.length; k++) {
      var box = selLayer.children[k];
      var el = selectedList[k];
      if (!el || !el.isConnected) {
        box.style.display = "none";
        continue;
      }
      var rr = el.getBoundingClientRect();
      box.style.display = "block";
      box.style.left = rr.left + "px";
      box.style.top = rr.top + "px";
      box.style.width = Math.max(0, rr.width) + "px";
      box.style.height = Math.max(0, rr.height) + "px";
      var primary = el === selected;
      box.style.border = primary ? "2px solid #3b82f6" : "1px dashed #60a5fa";
      box.style.background = primary
        ? "rgba(59,130,246,0.10)"
        : "rgba(96,165,250,0.06)";
    }

    var canShow =
      selected && selected.isConnected && !editingEl && !dragging && !resizing;
    if (canShow) {
      var r = selected.getBoundingClientRect();
      labelEl.style.display = "block";
      labelEl.textContent =
        shortLabel(selected) +
        (selectedList.length > 1 ? " · выбрано " + selectedList.length : "");
      var top = r.top - 19;
      if (top < 2) top = r.top + 2;
      labelEl.style.left = Math.max(2, r.left) + "px";
      labelEl.style.top = top + "px";

      // toolbar above the element (or below when there is no room)
      toolbar.style.display = "flex";
      var tw = toolbar.offsetWidth || 160;
      var th = toolbar.offsetHeight || 28;
      var left = Math.min(
        Math.max(4, r.left),
        Math.max(4, window.innerWidth - tw - 4),
      );
      var tTop = r.top - th - 6;
      if (tTop < 4)
        tTop = Math.min(window.innerHeight - th - 4, r.top + r.height + 6);
      toolbar.style.left = left + "px";
      toolbar.style.top = tTop + "px";

      // resize handles (single selection)
      var showHandles = selectedList.length === 1;
      ["e", "s", "se"].forEach(function (d) {
        var h = handles[d];
        if (!h) return;
        if (!showHandles) {
          h.style.display = "none";
          return;
        }
        h.style.display = "block";
        if (d === "e") {
          h.style.left = r.right - 4 + "px";
          h.style.top = r.top + r.height / 2 - 4 + "px";
        } else if (d === "s") {
          h.style.left = r.left + r.width / 2 - 4 + "px";
          h.style.top = r.bottom - 4 + "px";
        } else {
          h.style.left = r.right - 6 + "px";
          h.style.top = r.bottom - 6 + "px";
        }
      });
    } else {
      labelEl.style.display = "none";
      toolbar.style.display = "none";
      handles.e.style.display = "none";
      handles.s.style.display = "none";
      handles.se.style.display = "none";
    }
  }

  // ---- selection ----

  function select(el, additive, user) {
    if (!el || el.nodeType !== 1 || isOwn(el)) return;
    if (additive) {
      var idx = selectedList.indexOf(el);
      if (idx >= 0) {
        selectedList.splice(idx, 1);
        if (selected === el)
          selected = selectedList[selectedList.length - 1] || null;
      } else {
        selectedList.push(el);
        selected = el;
      }
    } else {
      selectedList = [el];
      selected = el;
    }
    lastSelectedId = selected ? studioId(selected) : null;
    refreshBoxes();
    sendSelected(!!user);
  }

  function clearSelection() {
    selected = null;
    selectedList = [];
    lastSelectedId = null;
    editingEl = null;
    refreshBoxes();
  }

  function isVoidTag(tag) {
    return (
      [
        "img",
        "input",
        "br",
        "hr",
        "meta",
        "link",
        "source",
        "area",
        "base",
        "col",
        "embed",
        "param",
        "track",
        "wbr",
        "textarea",
        "select",
      ].indexOf(tag) >= 0
    );
  }

  // ---- drag & drop move ----

  function dropTargetAt(x, y, dragEl) {
    var under = document.elementFromPoint(x, y);
    if (!under || isOwn(under)) return null;
    var el = under;
    while (el && (el === dragEl || dragEl.contains(el))) {
      el = el.parentElement;
      if (el === document.body || el === document.documentElement) return null;
    }
    if (!el || el === document.documentElement) return null;
    var r = el.getBoundingClientRect();
    var rel = r.height > 0 ? (y - r.top) / r.height : 0.5;
    var pos;
    if (rel < 0.25) pos = "before";
    else if (rel > 0.75) pos = "after";
    else
      pos =
        isVoidTag(tagOf(el)) ||
        [
          "p",
          "span",
          "a",
          "button",
          "label",
          "h1",
          "h2",
          "h3",
          "h4",
          "h5",
          "h6",
          "img",
          "input",
        ].indexOf(tagOf(el)) >= 0
          ? rel < 0.5
            ? "before"
            : "after"
          : "append";
    return { el: el, position: pos };
  }

  function showDrop(target) {
    if (!target || !dropBox) {
      if (dropBox) dropBox.style.display = "none";
      return;
    }
    var r = target.el.getBoundingClientRect();
    dropBox.style.display = "block";
    if (target.position === "before") {
      dropBox.style.left = r.left + "px";
      dropBox.style.top = r.top - 2 + "px";
      dropBox.style.width = r.width + "px";
      dropBox.style.height = "4px";
    } else if (target.position === "after") {
      dropBox.style.left = r.left + "px";
      dropBox.style.top = r.bottom - 2 + "px";
      dropBox.style.width = r.width + "px";
      dropBox.style.height = "4px";
    } else {
      dropBox.style.left = r.left + "px";
      dropBox.style.top = r.top + "px";
      dropBox.style.width = r.width + "px";
      dropBox.style.height = r.height + "px";
    }
  }

  function applyLiveMove(dragEl, target) {
    if (!dragEl || !target || !target.el) return false;
    var el = target.el;
    if (el === dragEl || dragEl.contains(el)) return false;
    if (target.position === "before")
      el.parentElement && el.parentElement.insertBefore(dragEl, el);
    else if (target.position === "after")
      el.parentElement && el.parentElement.insertBefore(dragEl, el.nextSibling);
    else el.appendChild(dragEl);
    return true;
  }

  function startMoveFromHandle(ev) {
    if (mode !== "select" || !selected) return;
    ev.preventDefault();
    ev.stopPropagation();
    var r = selected.getBoundingClientRect();
    dragging = { el: selected, target: null, fromHandle: true };
    dragCandidate = { el: selected, x: ev.clientX, y: ev.clientY };
    hoverBox.style.display = "none";
    hideBoxModel();
  }

  // ---- resize ----

  function startResize(ev, dir) {
    if (mode !== "select" || !selected) return;
    ev.preventDefault();
    ev.stopPropagation();
    var r = selected.getBoundingClientRect();
    resizing = {
      el: selected,
      dir: dir,
      x: ev.clientX,
      y: ev.clientY,
      w: r.width,
      h: r.height,
      nw: r.width,
      nh: r.height,
    };
    toolbar.style.display = "none";
    hoverBox.style.display = "none";
    hideBoxModel();
  }

  function onResizeMove(e) {
    if (!resizing) return false;
    e.preventDefault();
    var dx = e.clientX - resizing.x;
    var dy = e.clientY - resizing.y;
    var nw = resizing.w;
    var nh = resizing.h;
    if (resizing.dir === "e" || resizing.dir === "se")
      nw = Math.max(8, resizing.w + dx);
    if (resizing.dir === "s" || resizing.dir === "se")
      nh = Math.max(8, resizing.h + dy);
    if (resizing.dir === "se" && e.shiftKey && resizing.w > 0) {
      var ratio = resizing.h / resizing.w;
      if (Math.abs(dx) >= Math.abs(dy)) nh = Math.max(8, nw * ratio);
      else nw = Math.max(8, nh / ratio);
    }
    resizing.nw = nw;
    resizing.nh = nh;
    resizing.el.style.width = Math.round(nw) + "px";
    resizing.el.style.height = Math.round(nh) + "px";
    refreshBoxes();
    return true;
  }

  function finishResize(e) {
    if (!resizing) return false;
    var rz = resizing;
    resizing = null;
    var id = studioId(rz.el);
    post("resizeRequest", {
      id: id,
      width: Math.round(rz.nw),
      height: Math.round(rz.nh),
    });
    refreshBoxes();
    return true;
  }

  // ---- inline text editing ----

  function startInlineEdit(el) {
    if (!el || !el.isConnected) return;
    if (el.children && el.children.length > 0) {
      post("textEditBlocked", { id: studioId(el) });
      return;
    }
    if (editingEl) commitInlineEdit(true);
    editingEl = el;
    editingOriginal = el.innerHTML;
    el.setAttribute("contenteditable", "true");
    el.setAttribute("spellcheck", "false");
    el.style.outline = "2px solid #3b82f6";
    el.style.outlineOffset = "2px";
    try {
      el.focus();
      var range = document.createRange();
      range.selectNodeContents(el);
      var sel = window.getSelection();
      sel.removeAllRanges();
      sel.addRange(range);
    } catch (e) {}
    refreshBoxes();
    el.addEventListener("blur", function onBlur() {
      el.removeEventListener("blur", onBlur);
      if (editingEl === el) commitInlineEdit(true);
    });
    el.addEventListener("keydown", function onKey(ev) {
      if (editingEl !== el) {
        el.removeEventListener("keydown", onKey);
        return;
      }
      ev.stopPropagation();
      if (ev.key === "Enter" && !ev.shiftKey) {
        ev.preventDefault();
        el.removeEventListener("keydown", onKey);
        commitInlineEdit(true);
      } else if (ev.key === "Escape") {
        ev.preventDefault();
        ev.stopPropagation();
        el.removeEventListener("keydown", onKey);
        commitInlineEdit(false);
      }
    });
  }

  function commitInlineEdit(save) {
    if (!editingEl) return;
    var el = editingEl;
    editingEl = null;
    el.removeAttribute("contenteditable");
    el.removeAttribute("spellcheck");
    el.style.outline = "";
    el.style.outlineOffset = "";
    var id = studioId(el);
    if (save) {
      var value = (el.textContent || "").trim();
      el.textContent = value;
      post("textEdit", { id: id, value: value });
    } else {
      el.innerHTML = editingOriginal;
    }
    refreshBoxes();
    sendTree(true);
    sendSelected();
  }

  // ---- actions ----

  function handleToolbarAction(act) {
    if (!selected) return;
    if (act === "parent") {
      var p = selected.parentElement;
      if (p && p !== document.documentElement) select(p, false);
    } else if (act === "edit") {
      startInlineEdit(selected);
    } else if (act === "duplicate") {
      duplicateLive();
    } else if (act === "hide") {
      hideLive();
    } else if (act === "trash") {
      deleteLive();
    }
  }

  function duplicateLive() {
    connectedSelected();
    var els = selectedList.slice();
    if (!els.length) return;
    var ids = [];
    els.forEach(function (el) {
      ids.push(studioId(el));
      var clone = el.cloneNode(true);
      clone.removeAttribute("data-studio-id");
      if (el.parentElement)
        el.parentElement.insertBefore(clone, el.nextSibling);
    });
    refreshBoxes();
    sendTree(true);
    post("duplicateRequest", { ids: ids });
  }

  function hideLive() {
    connectedSelected();
    var els = selectedList.slice();
    if (!els.length) return;
    var ids = [];
    els.forEach(function (el) {
      if (el === document.body || el === document.documentElement) return;
      ids.push(studioId(el));
      el.setAttribute("hidden", "");
    });
    clearSelection();
    sendTree(true);
    post("selectionCleared", {});
    post("hideRequest", { ids: ids, hidden: true });
  }

  function deleteLive() {
    connectedSelected();
    var els = selectedList.slice();
    if (!els.length) return;
    var ids = [];
    els.forEach(function (el) {
      if (el === document.body || el === document.documentElement) return;
      ids.push(studioId(el));
      el.remove();
    });
    clearSelection();
    sendTree(true);
    post("selectionCleared", {});
    post("deleteRequest", { ids: ids });
  }

  function buildSelector(el) {
    if (!el || el.nodeType !== 1) return "";
    if (el.id) {
      try {
        var byId = "#" + CSS.escape(el.id);
        if (document.querySelectorAll(byId).length === 1) return byId;
      } catch (e) {}
    }
    var parts = [];
    var cur = el;
    var guard = 0;
    while (cur && cur.nodeType === 1 && cur !== document.body && guard < 8) {
      guard++;
      if (cur.id) {
        parts.unshift(
          "#" + (window.CSS && CSS.escape ? CSS.escape(cur.id) : cur.id),
        );
        break;
      }
      var seg = tagOf(cur);
      if (cur.classList && cur.classList.length) {
        seg +=
          "." +
          Array.prototype.slice
            .call(cur.classList)
            .filter(function (c) {
              return c.indexOf("studio-anim-") !== 0;
            })
            .slice(0, 3)
            .map(function (c) {
              return window.CSS && CSS.escape ? CSS.escape(c) : c;
            })
            .join(".");
      }
      var parent = cur.parentElement;
      if (parent && seg.indexOf(".") < 0) {
        var same = 0;
        var total = 0;
        for (var i = 0; i < parent.children.length; i++) {
          if (tagOf(parent.children[i]) === tagOf(cur)) {
            total++;
            if (parent.children[i] === cur) same = total;
          }
        }
        if (total > 1) seg += ":nth-of-type(" + same + ")";
      }
      parts.unshift(seg);
      var candidate = parts.join(" > ");
      try {
        if (document.querySelectorAll(candidate).length === 1) return candidate;
      } catch (e) {}
      cur = parent;
    }
    return parts.join(" > ");
  }

  // ---- context menu ----

  function hideContextMenu() {
    if (contextMenu) contextMenu.style.display = "none";
  }

  function showContextMenu(el, x, y) {
    if (!contextMenu) {
      contextMenu = document.createElement("div");
      contextMenu.setAttribute("data-studio-menu", "1");
      contextMenu.style.cssText =
        "position:fixed;display:none;min-width:200px;padding:4px;background:#14171c;border:1px solid #3b4250;border-radius:7px;box-shadow:0 8px 24px rgba(0,0,0,.5);pointer-events:auto;z-index:10;font:12px/1.3 'Segoe UI',sans-serif;color:#e6e9ee;";
      overlay.appendChild(contextMenu);
    }
    contextMenu.innerHTML = "";
    var items = [
      ["parent", "↑  Выбрать родителя"],
      ["edit", "✎  Редактировать текст"],
      ["duplicate", "⧉  Дублировать"],
      ["hide", "⊘  Скрыть"],
      ["trash", "✕  Удалить"],
      ["sep", ""],
      ["copy-html", "Копировать HTML"],
      ["copy-selector", "Копировать селектор"],
    ];
    items.forEach(function (it) {
      if (it[0] === "sep") {
        var sep = document.createElement("div");
        sep.style.cssText = "height:1px;background:#2b313c;margin:4px 2px;";
        contextMenu.appendChild(sep);
        return;
      }
      var btn = document.createElement("button");
      btn.type = "button";
      btn.textContent = it[1];
      btn.style.cssText =
        "display:block;width:100%;text-align:left;padding:5px 8px;border:none;border-radius:4px;background:transparent;color:" +
        (it[0] === "trash" ? "#f0616d" : "#e6e9ee") +
        ";font:inherit;cursor:pointer;white-space:nowrap;";
      btn.addEventListener("mouseenter", function () {
        btn.style.background = "#232a34";
      });
      btn.addEventListener("mouseleave", function () {
        btn.style.background = "transparent";
      });
      btn.addEventListener("mousedown", function (ev) {
        ev.preventDefault();
        ev.stopPropagation();
      });
      btn.addEventListener("click", function (ev) {
        ev.preventDefault();
        ev.stopPropagation();
        hideContextMenu();
        if (it[0] === "parent") handleToolbarAction("parent");
        else if (it[0] === "edit") startInlineEdit(selected);
        else if (it[0] === "duplicate") duplicateLive();
        else if (it[0] === "hide") hideLive();
        else if (it[0] === "trash") deleteLive();
        else if (it[0] === "copy-html")
          post("copyText", { text: el.outerHTML });
        else if (it[0] === "copy-selector")
          post("copyText", { text: buildSelector(el) });
      });
      contextMenu.appendChild(btn);
    });
    contextMenu.style.display = "block";
    var mw = contextMenu.offsetWidth || 210;
    var mh = contextMenu.offsetHeight || 240;
    contextMenu.style.left =
      Math.max(4, Math.min(x, window.innerWidth - mw - 4)) + "px";
    contextMenu.style.top =
      Math.max(4, Math.min(y, window.innerHeight - mh - 4)) + "px";
  }

  // ---- DOM events ----

  function onMouseDown(e) {
    if (actionPassthrough) return;
    if (mode !== "select") return;
    if (isOwn(e.target)) return;
    if (editingEl && (e.target === editingEl || editingEl.contains(e.target)))
      return;
    hideContextMenu();
    if (editingEl) {
      commitInlineEdit(true);
    }
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();
    dragCandidate = { el: e.target, x: e.clientX, y: e.clientY };
  }

  function onMouseMove(e) {
    if (actionPassthrough) return;
    if (mode !== "select") return;
    if (resizing) {
      onResizeMove(e);
      return;
    }
    if (isOwn(e.target) && !dragging) return;
    if (dragCandidate && !dragging) {
      var dx = e.clientX - dragCandidate.x;
      var dy = e.clientY - dragCandidate.y;
      if (dx * dx + dy * dy > 36) {
        var dragEl =
          selected && selected.contains(dragCandidate.el)
            ? selected
            : dragCandidate.el;
        if (
          dragEl &&
          dragEl !== document.body &&
          dragEl !== document.documentElement
        ) {
          dragging = { el: dragEl, target: null };
          hoverBox.style.display = "none";
          hideBoxModel();
          toolbar.style.display = "none";
        }
      }
    }
    if (dragging) {
      e.preventDefault();
      dragging.target = dropTargetAt(e.clientX, e.clientY, dragging.el);
      showDrop(dragging.target);
      return;
    }
    var t = e.target;
    if (t && t.nodeType === 1 && !isOwn(t) && !editingEl) {
      hover = t;
      refreshBoxes();
    }
  }

  function onMouseUp(e) {
    if (actionPassthrough) return;
    if (mode !== "select") return;
    if (isOwn(e.target)) return;
    if (editingEl && (e.target === editingEl || editingEl.contains(e.target)))
      return;
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();
    if (resizing) {
      finishResize(e);
      dragCandidate = null;
      return;
    }
    if (dragging) {
      var d = dragging;
      dragging = null;
      showDrop(null);
      if (d.target && applyLiveMove(d.el, d.target)) {
        refreshBoxes();
        sendTree(true);
        sendSelected();
        post("moveRequest", {
          id: studioId(d.el),
          targetId: studioId(d.target.el),
          position: d.target.position,
        });
      }
      dragCandidate = null;
      return;
    }
    if (dragCandidate) {
      var el = dragCandidate.el;
      dragCandidate = null;
      var additive = e.ctrlKey || e.metaKey || e.shiftKey;
      select(el, additive, true);
    }
  }

  function onClick(e) {
    if (actionPassthrough) return;
    if (mode !== "select") return;
    if (isOwn(e.target)) return;
    if (editingEl && (e.target === editingEl || editingEl.contains(e.target)))
      return;
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();
  }

  function onDblClick(e) {
    if (actionPassthrough) return;
    if (mode !== "select") return;
    if (isOwn(e.target)) return;
    if (editingEl) return;
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();
    var t = e.target;
    if (t && t.nodeType === 1) {
      select(t, false, true);
      startInlineEdit(t);
    }
  }

  function onContextMenu(e) {
    if (actionPassthrough) return;
    if (mode !== "select") return;
    if (isOwn(e.target)) return;
    if (editingEl && (e.target === editingEl || editingEl.contains(e.target)))
      return;
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();
    var t = e.target;
    if (t && t.nodeType === 1) {
      if (selectedList.indexOf(t) < 0) select(t, false, true);
      showContextMenu(selected || t, e.clientX, e.clientY);
    }
  }

  function onKeyDown(e) {
    if (editingEl) return;
    if (mode !== "select") return;
    if (e.key === "Escape") {
      hideContextMenu();
      clearSelection();
      post("selectionCleared", {});
    }
  }

  function onScroll() {
    if (mode === "select") {
      hideContextMenu();
      refreshBoxes();
    }
  }

  function bindDomEvents() {
    window.addEventListener("mousedown", onMouseDown, true);
    window.addEventListener("mousemove", onMouseMove, true);
    window.addEventListener("mouseup", onMouseUp, true);
    window.addEventListener("click", onClick, true);
    window.addEventListener("dblclick", onDblClick, true);
    window.addEventListener("contextmenu", onContextMenu, true);
    window.addEventListener("keydown", onKeyDown, true);
    window.addEventListener("scroll", onScroll, true);
    window.addEventListener("resize", onScroll, true);
    window.addEventListener(
      "mouseover",
      function (e) {
        if (actionPassthrough) return;
        if (mode !== "select") return;
        if (editingEl) return;
        if (e.target && e.target.nodeType === 1 && !isOwn(e.target)) {
          hover = e.target;
          refreshBoxes();
        }
      },
      true,
    );
    window.addEventListener(
      "mouseout",
      function (e) {
        if (actionPassthrough) return;
        if (mode !== "select") return;
        if (!e.relatedTarget) {
          hover = null;
          refreshBoxes();
        }
      },
      true,
    );
    document.addEventListener("mousedown", function (e) {
      if (
        contextMenu &&
        contextMenu.style.display === "block" &&
        !isOwn(e.target)
      )
        hideContextMenu();
    });
  }

  // ---- ops ----

  function applyOp(op, id, payload) {
    payload = payload || {};
    var el = id ? resolve(id) : selected;
    if (!el && op !== "addElement")
      return { ok: false, error: "Элемент не найден" };
    switch (op) {
      case "setText":
        el.textContent = payload.value != null ? String(payload.value) : "";
        break;
      case "setAttr":
        if (payload.name)
          el.setAttribute(
            payload.name,
            payload.value != null ? String(payload.value) : "",
          );
        break;
      case "removeAttr":
        if (payload.name) el.removeAttribute(payload.name);
        break;
      case "setStyle":
        if (payload.name) {
          if (payload.value)
            el.style.setProperty(payload.name, String(payload.value));
          else el.style.removeProperty(payload.name);
        }
        break;
      case "duplicateElement": {
        var clone = el.cloneNode(true);
        clone.removeAttribute("data-studio-id");
        if (el.parentElement)
          el.parentElement.insertBefore(clone, el.nextSibling);
        break;
      }
      case "addElement": {
        var target = el;
        if (!target)
          return { ok: false, error: "Не найден родитель для добавления" };
        var tpl = document.createElement("template");
        tpl.innerHTML = String(payload.html || "").trim();
        var nodes = Array.prototype.slice.call(tpl.content.childNodes);
        var pos = payload.position || "append";
        for (var i = 0; i < nodes.length; i++) {
          var n = nodes[i];
          if (pos === "append") target.appendChild(n);
          else if (pos === "prepend") target.insertBefore(n, target.firstChild);
          else if (pos === "before")
            target.parentElement &&
              target.parentElement.insertBefore(n, target);
          else if (pos === "after")
            target.parentElement &&
              target.parentElement.insertBefore(n, target.nextSibling);
        }
        break;
      }
      case "removeElement":
        if (selected && (selected === el || el.contains(selected)))
          clearSelection();
        el.remove();
        break;
      case "moveElement": {
        var t = payload.targetId ? resolve(payload.targetId) : null;
        if (!t) return { ok: false, error: "Целевой элемент не найден" };
        if (t === el || el.contains(t))
          return { ok: false, error: "Нельзя переместить элемент внутрь себя" };
        var p2 = payload.position || "append";
        if (p2 === "before")
          t.parentElement && t.parentElement.insertBefore(el, t);
        else if (p2 === "after")
          t.parentElement && t.parentElement.insertBefore(el, t.nextSibling);
        else if (p2 === "prepend") t.insertBefore(el, t.firstChild);
        else t.appendChild(el);
        break;
      }
      default:
        return { ok: false, error: "Неизвестная операция " + op };
    }
    refreshBoxes();
    sendTree(true);
    if (selected && selected.isConnected) sendSelected();
    return { ok: true };
  }

  // ---- requests from editor ----

  function matchingRules(el) {
    var out = [];
    var seen = {};
    function walk(rules, media, depth) {
      if (!rules || depth > 4) return;
      for (var i = 0; i < rules.length; i++) {
        var r = rules[i];
        try {
          if (r.type === 1 && r.selectorText) {
            if (el.matches(r.selectorText)) {
              var props = [];
              for (var j = 0; j < r.style.length && props.length < 30; j++) {
                var p = r.style[j];
                props.push({ name: p, value: r.style.getPropertyValue(p) });
              }
              if (!props.length) continue;
              var key =
                r.selectorText +
                "|" +
                props
                  .map(function (x) {
                    return x.name + ":" + x.value;
                  })
                  .join(";");
              if (seen[key]) continue;
              seen[key] = true;
              out.push({
                selector: r.selectorText,
                media: media || "",
                props: props,
              });
              if (out.length >= 40) return;
            }
          } else if (r.cssRules) {
            if (r.type === 4 && r.media) {
              var cond = r.conditionText || r.media.mediaText || "";
              var ok = false;
              try {
                ok = window.matchMedia(cond).matches;
              } catch (e) {}
              if (ok)
                walk(
                  r.cssRules,
                  (media ? media + " · " : "") + "@media " + cond,
                  depth + 1,
                );
            } else if (r.type === 12 || r.type === 3) {
              walk(r.cssRules, media, depth + 1);
            }
          }
        } catch (e) {}
      }
    }
    for (var s = 0; s < document.styleSheets.length; s++) {
      var sheet = document.styleSheets[s];
      try {
        var rules = sheet.cssRules;
        if (rules) walk(rules, "", 0);
      } catch (e) {}
    }
    return out;
  }

  function auditItems(elements, mapper) {
    var out = [];
    for (var i = 0; i < elements.length && out.length < 80; i++) {
      var el = elements[i];
      var item = mapper(el);
      if (item) out.push(item);
    }
    return out;
  }

  function itemOf(el, text) {
    return {
      id: studioId(el),
      label: shortLabel(el),
      text: (text || "").slice(0, 80),
    };
  }

  function runAudits() {
    var all = Array.prototype.slice
      .call(document.querySelectorAll("*"))
      .filter(function (el) {
        return !isOwn(el);
      });
    var groups = [];
    function add(id, title, severity, description, items) {
      if (items && items.length) {
        groups.push({
          id: id,
          title: title,
          severity: severity,
          description: description,
          items: items,
        });
      }
    }
    var html = document.documentElement;
    if (!html.getAttribute("lang")) {
      add(
        "html-lang",
        "Не указан язык страницы (lang)",
        "warn",
        'Добавьте lang="ru" (или другой) в <html> в index.html — это помогает скринридерам и переводам.',
        [{ id: studioId(html), label: "html", text: "<html> без lang" }],
      );
    }
    if (!document.title || !document.title.trim()) {
      add(
        "title",
        "Нет заголовка страницы (<title>)",
        "warn",
        "Укажите <title> в index.html.",
        [{ id: studioId(html), label: "title", text: "пусто" }],
      );
    }
    var idMap = {};
    all.forEach(function (el) {
      if (el.id) (idMap[el.id] = idMap[el.id] || []).push(el);
    });
    var dupItems = [];
    Object.keys(idMap).forEach(function (id) {
      if (idMap[id].length > 1 && dupItems.length < 60) {
        dupItems.push({
          id: studioId(idMap[id][0]),
          label: "#" + id,
          text: "Встречается " + idMap[id].length + " раз",
        });
      }
    });
    add(
      "dup-ids",
      "Дублирующиеся id",
      "error",
      "Идентификатор должен быть уникальным на странице — иначе ссылки, стили и JS работают непредсказуемо.",
      dupItems,
    );
    add(
      "img-alt",
      "Изображения без alt",
      "warn",
      'Добавьте атрибут alt (или alt="" для декоративных картинок) — это доступность и запасной текст.',
      auditItems(all, function (el) {
        if (tagOf(el) === "img" && !el.hasAttribute("alt")) {
          return itemOf(el, el.getAttribute("src") || "без src");
        }
        return null;
      }),
    );
    add(
      "empty-links",
      "Ссылки с пустым href",
      "warn",
      'У ссылки <a> нет адреса (href="" или href="#"). Укажите реальный URL или замените на кнопку.',
      auditItems(all, function (el) {
        if (tagOf(el) === "a") {
          var href = el.getAttribute("href");
          if (href === null || href.trim() === "" || href.trim() === "#")
            return itemOf(el, el.textContent || "без текста");
        }
        return null;
      }),
    );
    add(
      "a11y-name",
      "Кнопки и ссылки без доступного имени",
      "warn",
      "У интерактивного элемента нет текста, aria-label или title — скринридер не поймёт, что он делает.",
      auditItems(all, function (el) {
        var tag = tagOf(el);
        if (tag !== "button" && tag !== "a") return null;
        var name =
          (el.textContent || "").trim() ||
          el.getAttribute("aria-label") ||
          el.getAttribute("title") ||
          "";
        if (!name && el.querySelector("img[alt]:not([alt=''])") === null) {
          return itemOf(el, "нет текста/aria-label");
        }
        return null;
      }),
    );
    add(
      "inputs-label",
      "Поля ввода без подписи",
      "warn",
      "У поля нет label, aria-label, title или placeholder — непонятно, что вводить.",
      auditItems(all, function (el) {
        var tag = tagOf(el);
        if (tag !== "input" && tag !== "select" && tag !== "textarea")
          return null;
        if (
          tag === "input" &&
          /^(hidden|submit|button|reset)$/i.test(el.getAttribute("type") || "")
        )
          return null;
        var labelled =
          el.getAttribute("aria-label") ||
          el.getAttribute("title") ||
          el.getAttribute("placeholder");
        if (!labelled && el.id) {
          try {
            labelled = !!document.querySelector(
              'label[for="' +
                (window.CSS && CSS.escape ? CSS.escape(el.id) : el.id) +
                '"]',
            );
          } catch (e) {}
        }
        if (!labelled && el.closest("label")) labelled = true;
        if (!labelled) return itemOf(el, "нет label/aria-label/placeholder");
        return null;
      }),
    );
    add(
      "inline-styles",
      "Inline-стили на элементах",
      "info",
      "Стили в атрибуте style перекрывают CSS-файлы и плохо переиспользуются. По возможности выносите их в классы или CSS-правила.",
      auditItems(all, function (el) {
        if (el === document.body || el === html) return null;
        var st = el.getAttribute("style");
        if (st && st.trim()) return itemOf(el, st.trim());
        return null;
      }),
    );
    add(
      "hidden",
      "Скрытые элементы",
      "info",
      "Элементы со скрытием (hidden / display:none) не видны в превью. Их можно вернуть через иконку глаза в дереве слоёв.",
      auditItems(all, function (el) {
        if (el === html || el === document.body) return null;
        if (el.hasAttribute("hidden")) return itemOf(el, "hidden");
        try {
          if (
            getComputedStyle(el).display === "none" &&
            !el.hasAttribute("data-studio-overlay")
          )
            return itemOf(el, "display: none");
        } catch (e) {}
        return null;
      }),
    );
    if (all.length > 1500) {
      add(
        "dom-size",
        "Большой DOM",
        "info",
        "На странице больше 1500 элементов — это замедляет отрисовку и стилизацию.",
        [{ id: "", label: all.length + " элементов", text: "порог 1500" }],
      );
    }
    return groups;
  }

  // ---- preview actions ----

  var INTERACTIVE_SELECTOR =
    'button, a[href], input, select, textarea, summary, [role="button"], [role="tab"], [role="link"], [role="menuitem"], [role="checkbox"], [role="switch"], [onclick], [tabindex]:not([tabindex="-1"])';
  var FILLABLE_SELECTOR =
    'input:not([type="hidden"]), textarea, select, [contenteditable="true"], [contenteditable=""]';

  function normText(s) {
    return String(s == null ? "" : s)
      .replace(/\s+/g, " ")
      .trim();
  }

  function isVisible(el) {
    if (!el || !el.isConnected) return false;
    var r = el.getBoundingClientRect();
    if (r.width <= 0 || r.height <= 0) return false;
    var cs = getComputedStyle(el);
    if (cs.visibility === "hidden" || cs.display === "none") return false;
    if (el.closest && el.closest("[hidden]")) return false;
    return true;
  }

  function isDisabled(el) {
    return !!el.disabled || el.getAttribute("aria-disabled") === "true";
  }

  function elementText(el) {
    var t = normText(el.innerText || el.textContent || "");
    if (!t)
      t = normText(
        el.getAttribute("aria-label") || el.getAttribute("title") || "",
      );
    if (!t && /^(input|textarea|select)$/.test(tagOf(el)))
      t = normText(
        el.getAttribute("placeholder") ||
          el.getAttribute("alt") ||
          el.value ||
          "",
      );
    return t.slice(0, 80);
  }

  function targetInfo(el) {
    return {
      selector: buildSelector(el),
      tag: tagOf(el),
      id: el.id || "",
      text: elementText(el),
      role: el.getAttribute("role") || "",
    };
  }

  function interactiveInfo(el) {
    var r = el.getBoundingClientRect();
    return {
      selector: buildSelector(el),
      tag: tagOf(el),
      id: el.id || "",
      text: elementText(el),
      role: el.getAttribute("role") || "",
      type: el.getAttribute("type") || "",
      disabled: isDisabled(el),
      rect: {
        x: Math.round(r.left),
        y: Math.round(r.top),
        width: Math.round(r.width),
        height: Math.round(r.height),
      },
    };
  }

  function interactiveElements(limit, withLabels) {
    var sel = withLabels
      ? INTERACTIVE_SELECTOR + ", label"
      : INTERACTIVE_SELECTOR;
    var nodes;
    try {
      nodes = document.querySelectorAll(sel);
    } catch (e) {
      return [];
    }
    var list = [];
    var skip = ["html", "head", "script", "style", "meta", "link"];
    for (var i = 0; i < nodes.length; i++) {
      if (limit && list.length >= limit) break;
      var el = nodes[i];
      if (isOwn(el) || skip.indexOf(tagOf(el)) >= 0) continue;
      if (!isVisible(el)) continue;
      list.push(el);
    }
    return list;
  }

  function clickLabels(el) {
    var out = [];
    function add(s) {
      s = normText(s).toLowerCase();
      if (s && out.indexOf(s) < 0) out.push(s);
    }
    add(el.innerText || el.textContent || "");
    add(el.getAttribute("aria-label"));
    add(el.getAttribute("title"));
    add(el.getAttribute("placeholder"));
    add(el.getAttribute("alt"));
    if (/^(input|textarea|select)$/.test(tagOf(el)) && el.value != null)
      add(String(el.value));
    return out;
  }

  function fieldLabels(el) {
    var out = [];
    function add(s) {
      s = normText(s).toLowerCase();
      if (s && out.indexOf(s) < 0) out.push(s);
    }
    add(el.getAttribute("placeholder"));
    add(el.getAttribute("aria-label"));
    add(el.getAttribute("title"));
    add(el.getAttribute("name"));
    add(el.getAttribute("id"));
    var by = el.getAttribute("aria-labelledby");
    if (by) {
      by.split(/\s+/).forEach(function (id) {
        var n = document.getElementById(id);
        if (n) add(n.innerText || n.textContent || "");
      });
    }
    if (el.id) {
      try {
        var esc = window.CSS && CSS.escape ? CSS.escape(el.id) : el.id;
        var list = document.querySelectorAll('label[for="' + esc + '"]');
        for (var i = 0; i < list.length; i++)
          add(list[i].innerText || list[i].textContent || "");
      } catch (e) {}
    }
    var wrap = el.closest ? el.closest("label") : null;
    if (wrap) add(wrap.innerText || wrap.textContent || "");
    return out;
  }

  function matchRank(labels, q) {
    var rank = -1;
    for (var i = 0; i < labels.length; i++) {
      var l = labels[i];
      if (!l) continue;
      if (l === q) return 0;
      if (l.indexOf(q) === 0) {
        if (rank < 0 || rank > 1) rank = 1;
      } else if (l.indexOf(q) >= 0 && rank < 0) {
        rank = 2;
      }
    }
    return rank;
  }

  function pickByText(list, labelFn, text, index) {
    var q = normText(text).toLowerCase();
    if (!q) return null;
    var buckets = [[], [], []];
    for (var i = 0; i < list.length; i++) {
      var rank = matchRank(labelFn(list[i]), q);
      if (rank >= 0) buckets[rank].push(list[i]);
    }
    var matches = buckets[0].concat(buckets[1], buckets[2]);
    if (!matches.length) return null;
    var idx =
      typeof index === "number" && isFinite(index) ? Math.floor(index) : 0;
    if (idx < 0) idx = 0;
    return matches[idx] || null;
  }

  function openDialogs() {
    var out = [];
    var list = document.querySelectorAll("dialog[open]");
    for (var i = 0; i < list.length && out.length < 30; i++) {
      var d = list[i];
      if (isOwn(d) || !d.open) continue;
      out.push({
        id: d.id || "",
        open: true,
        text: normText(d.innerText || d.textContent || "").slice(0, 80),
      });
    }
    return out;
  }

  function mapInfos() {
    var els = document.querySelectorAll(
      ".leaflet-container, .maplibregl-map, [id]",
    );
    var out = [];
    for (var i = 0; i < els.length && out.length < 10; i++) {
      var el = els[i];
      if (isOwn(el) || !isVisible(el)) continue;
      var isMap =
        (el.classList &&
          (el.classList.contains("leaflet-container") ||
            el.classList.contains("maplibregl-map"))) ||
        (el.id && /map$/i.test(el.id));
      if (!isMap) continue;
      var r = el.getBoundingClientRect();
      out.push({
        selector: buildSelector(el),
        width: Math.round(r.width),
        height: Math.round(r.height),
        markers: el.querySelectorAll(".leaflet-marker-icon, .maplibregl-marker")
          .length,
      });
    }
    return out;
  }

  function fieldDisplayLabel(el) {
    var s = "";
    if (el.id) {
      try {
        var esc = window.CSS && CSS.escape ? CSS.escape(el.id) : el.id;
        var lab = document.querySelector('label[for="' + esc + '"]');
        if (lab) s = normText(lab.innerText || lab.textContent || "");
      } catch (e) {}
    }
    if (!s) {
      var wrap = el.closest ? el.closest("label") : null;
      if (wrap) s = normText(wrap.innerText || wrap.textContent || "");
    }
    if (!s)
      s = normText(
        el.getAttribute("aria-label") || el.getAttribute("title") || "",
      );
    if (!s) s = normText(el.getAttribute("placeholder") || "");
    if (!s)
      s = normText(el.getAttribute("name") || el.getAttribute("id") || "");
    return s.slice(0, 80);
  }

  function previewFields() {
    var nodes;
    try {
      nodes = document.querySelectorAll(FILLABLE_SELECTOR);
    } catch (e) {
      return [];
    }
    var out = [];
    var skipTypes = [
      "hidden",
      "checkbox",
      "radio",
      "range",
      "color",
      "file",
      "image",
      "submit",
      "button",
      "reset",
    ];
    for (var i = 0; i < nodes.length && out.length < 60; i++) {
      var el = nodes[i];
      if (isOwn(el) || !isVisible(el) || isDisabled(el)) continue;
      var tag = tagOf(el);
      var type = (el.getAttribute("type") || "").toLowerCase();
      if (tag === "input" && skipTypes.indexOf(type) >= 0) continue;
      var val = "";
      if (tag === "input" || tag === "textarea" || tag === "select")
        val = el.value != null ? String(el.value) : "";
      else val = normText(el.innerText || el.textContent || "");
      var secret = tag === "input" && type === "password";
      out.push({
        selector: buildSelector(el),
        tag: tag,
        id: el.id || "",
        type: type,
        label: fieldDisplayLabel(el),
        placeholder: el.getAttribute("placeholder") || "",
        value: secret ? "" : val,
        secret: secret,
        multiline: tag === "textarea" || el.isContentEditable,
      });
    }
    return out;
  }

  function previewSnapshot() {
    var els = interactiveElements(150, false);
    var elements = [];
    for (var i = 0; i < els.length; i++) elements.push(interactiveInfo(els[i]));
    return {
      url: location.href,
      title: document.title,
      viewport: { width: window.innerWidth, height: window.innerHeight },
      elements: elements,
      fields: previewFields(),
      dialogs: openDialogs(),
      maps: mapInfos(),
    };
  }

  function clickableOf(el) {
    var skip = ["html", "head", "script", "style", "meta", "link"];
    var cur = el;
    var guard = 0;
    while (cur && cur.nodeType === 1 && cur !== document.body && guard < 10) {
      guard++;
      if (!isOwn(cur) && skip.indexOf(tagOf(cur)) < 0 && isVisible(cur)) {
        try {
          if (cur.matches(INTERACTIVE_SELECTOR)) return cur;
        } catch (e) {}
      }
      cur = cur.parentElement;
    }
    return el;
  }

  function findBySelector(sel) {
    var list;
    try {
      list = document.querySelectorAll(sel);
    } catch (e) {
      return { bad: true };
    }
    for (var i = 0; i < list.length; i++) {
      var el = list[i];
      if (isOwn(el) || !isVisible(el)) continue;
      return clickableOf(el);
    }
    return null;
  }

  function dispatchMouse(el, type, x, y) {
    var init = {
      bubbles: true,
      cancelable: true,
      view: window,
      clientX: x,
      clientY: y,
      button: 0,
    };
    var ev = null;
    if (type.indexOf("pointer") === 0) {
      if (typeof window.PointerEvent !== "function") return;
      try {
        ev = new PointerEvent(type, init);
      } catch (e) {
        ev = null;
      }
    } else {
      ev = new MouseEvent(type, init);
    }
    if (ev) el.dispatchEvent(ev);
  }

  function nativeClick(el) {
    actionPassthrough = true;
    try {
      if (typeof el.click === "function") el.click();
      else dispatchMouse(el, "click", 0, 0);
    } finally {
      actionPassthrough = false;
    }
  }

  function performClick(el) {
    try {
      el.scrollIntoView({ block: "center", inline: "center" });
    } catch (e) {}
    var r = el.getBoundingClientRect();
    var x = Math.round(r.left + r.width / 2);
    var y = Math.round(r.top + r.height / 2);
    actionPassthrough = true;
    try {
      dispatchMouse(el, "pointerdown", x, y);
      dispatchMouse(el, "mousedown", x, y);
      dispatchMouse(el, "pointerup", x, y);
      dispatchMouse(el, "mouseup", x, y);
      if (typeof el.click === "function") el.click();
      else dispatchMouse(el, "click", x, y);
    } finally {
      actionPassthrough = false;
    }
  }

  function handlePreviewClick(d) {
    var requestId = d.requestId;
    var sel = typeof d.selector === "string" ? d.selector.trim() : "";
    var text = d.text != null ? String(d.text) : "";
    if (sel.length > 500)
      return respond(requestId, false, null, "Некорректный CSS-селектор");
    if (!sel && !text.trim())
      return respond(requestId, false, null, "Укажите selector или text");
    var how = "selector";
    var el = null;
    if (sel) {
      var found = findBySelector(sel);
      if (found && found.bad)
        return respond(requestId, false, null, "Некорректный CSS-селектор");
      el = found;
    }
    if (!el && text.trim()) {
      how = "text";
      el = pickByText(interactiveElements(0, true), clickLabels, text, d.index);
    }
    if (!el) {
      return respond(
        requestId,
        false,
        null,
        "Не найден элемент: " +
          (sel || text.trim()) +
          " (используйте preview_snapshot, чтобы увидеть доступные кнопки)",
      );
    }
    if (isDisabled(el))
      return respond(requestId, false, null, "Элемент disabled");
    var target = targetInfo(el);
    try {
      performClick(el);
    } catch (e) {
      return respond(
        requestId,
        false,
        null,
        String(e && e.message ? e.message : e),
      );
    }
    setTimeout(function () {
      try {
        respond(requestId, true, {
          ok: true,
          action: "click",
          how: how,
          target: target,
          url: location.href,
          title: document.title,
          dialogs: openDialogs(),
          maps: mapInfos(),
        });
      } catch (e) {
        respond(requestId, false, null, String(e && e.message ? e.message : e));
      }
    }, 120);
  }

  function isFillable(el) {
    if (!el || el.nodeType !== 1) return false;
    var tag = tagOf(el);
    if (tag === "input" || tag === "textarea" || tag === "select") return true;
    var ce = el.getAttribute("contenteditable");
    return ce === "" || ce === "true" || el.isContentEditable === true;
  }

  function fieldOf(el) {
    if (!el || el.nodeType !== 1) return null;
    if (isFillable(el)) return el;
    if (tagOf(el) === "label" && el.control) return el.control;
    if (el.querySelector) {
      var inner = el.querySelector(FILLABLE_SELECTOR);
      if (inner) return inner;
    }
    var cur = el.parentElement;
    var guard = 0;
    while (cur && cur !== document.body && guard < 4) {
      guard++;
      if (isFillable(cur)) return cur;
      if (tagOf(cur) === "label") {
        if (cur.control) return cur.control;
        var inner2 = cur.querySelector(FILLABLE_SELECTOR);
        if (inner2) return inner2;
      }
      cur = cur.parentElement;
    }
    return null;
  }

  function fillableElements() {
    var out = [];
    var list = document.querySelectorAll(
      'input, textarea, select, [contenteditable="true"], [contenteditable=""]',
    );
    for (var i = 0; i < list.length; i++) {
      var el = list[i];
      if (isOwn(el) || !isVisible(el)) continue;
      if (tagOf(el) === "input") {
        var type = (el.getAttribute("type") || "").toLowerCase();
        if (
          ["hidden", "submit", "button", "reset", "image", "file"].indexOf(
            type,
          ) >= 0
        )
          continue;
      }
      out.push(el);
    }
    return out;
  }

  function dispatchInputEvents(el) {
    el.dispatchEvent(new Event("input", { bubbles: true }));
    el.dispatchEvent(new Event("change", { bubbles: true }));
  }

  function setFieldValue(el, value) {
    var tag = tagOf(el);
    var str = value == null ? "" : String(value);
    if (tag === "select") {
      el.focus();
      el.value = str;
      dispatchInputEvents(el);
      return;
    }
    if (tag === "input") {
      var type = (el.getAttribute("type") || "").toLowerCase();
      if (type === "checkbox" || type === "radio") {
        var on = str === "true" || str === "1";
        var off = str === "false" || str === "0";
        el.focus();
        if ((on && !el.checked) || (off && el.checked)) nativeClick(el);
        return;
      }
    }
    if (tag === "input" || tag === "textarea") {
      el.focus();
      var proto =
        tag === "input"
          ? HTMLInputElement.prototype
          : HTMLTextAreaElement.prototype;
      var desc = Object.getOwnPropertyDescriptor(proto, "value");
      if (desc && desc.set) desc.set.call(el, str);
      else el.value = str;
      dispatchInputEvents(el);
      return;
    }
    el.focus();
    el.textContent = str;
    el.dispatchEvent(new Event("input", { bubbles: true }));
  }

  function handlePreviewFill(d) {
    var requestId = d.requestId;
    var sel = typeof d.selector === "string" ? d.selector.trim() : "";
    var text = d.text != null ? String(d.text) : "";
    if (sel.length > 500)
      return respond(requestId, false, null, "Некорректный CSS-селектор");
    if (!sel && !text.trim())
      return respond(requestId, false, null, "Укажите selector или text");
    var el = null;
    if (sel) {
      var list;
      try {
        list = document.querySelectorAll(sel);
      } catch (e) {
        return respond(requestId, false, null, "Некорректный CSS-селектор");
      }
      for (var i = 0; i < list.length; i++) {
        if (isOwn(list[i])) continue;
        var f = fieldOf(list[i]);
        if (f && !isOwn(f) && isVisible(f)) {
          el = f;
          break;
        }
      }
    }
    if (!el && text.trim())
      el = pickByText(fillableElements(), fieldLabels, text, d.index);
    if (!el) {
      return respond(
        requestId,
        false,
        null,
        "Не найдено поле ввода: " +
          (sel || text.trim()) +
          " (используйте preview_snapshot, чтобы увидеть элементы)",
      );
    }
    if (isDisabled(el))
      return respond(requestId, false, null, "Элемент disabled");
    try {
      setFieldValue(el, d.value);
    } catch (e) {
      return respond(
        requestId,
        false,
        null,
        String(e && e.message ? e.message : e),
      );
    }
    return respond(requestId, true, {
      ok: true,
      action: "fill",
      target: {
        selector: buildSelector(el),
        tag: tagOf(el),
        id: el.id || "",
        text: elementText(el),
      },
      value: d.value == null ? "" : String(d.value),
    });
  }

  function handleRequest(d) {
    try {
      if (d.type === "previewSnapshot") {
        return respond(d.requestId, true, previewSnapshot());
      }
      if (d.type === "previewProbe") {
        var probeSel = typeof d.selector === "string" ? d.selector.trim() : "";
        var probeText = d.text != null ? String(d.text) : "";
        var probeEl = null;
        if (probeSel) {
          var probeFound = findBySelector(probeSel);
          if (probeFound && !probeFound.bad) probeEl = probeFound;
        }
        if (!probeEl && probeText.trim()) {
          probeEl = pickByText(
            interactiveElements(0, true),
            clickLabels,
            probeText,
            d.index,
          );
        }
        return respond(d.requestId, true, {
          found: !!probeEl,
          target: probeEl ? targetInfo(probeEl) : null,
        });
      }
      if (d.type === "previewCloseDialogs") {
        var closed = [];
        var openDlgs = document.querySelectorAll("dialog[open]");
        for (var di = 0; di < openDlgs.length; di++) {
          var dlg = openDlgs[di];
          if (isOwn(dlg)) continue;
          closed.push(dlg.id || "dialog");
          try {
            dlg.close();
          } catch (e) {
            try {
              dlg.removeAttribute("open");
            } catch (e2) {}
          }
        }
        return respond(d.requestId, true, { closed: closed });
      }
      if (d.type === "previewClick") {
        return handlePreviewClick(d);
      }
      if (d.type === "previewFill") {
        return handlePreviewFill(d);
      }
      if (d.type === "getOuterHTML") {
        var el = resolve(d.id);
        if (!el) return respond(d.requestId, false, null, "Элемент не найден");
        return respond(d.requestId, true, el.outerHTML);
      }
      if (d.type === "getSelector") {
        var el2 = resolve(d.id);
        if (!el2) return respond(d.requestId, false, null, "Элемент не найден");
        return respond(d.requestId, true, buildSelector(el2));
      }
      if (d.type === "querySelectorAll") {
        var ids = [];
        try {
          var list = document.querySelectorAll(String(d.selector || ""));
          for (var i = 0; i < list.length && ids.length < 300; i++) {
            var e2 = list[i];
            if (isOwn(e2)) continue;
            if (
              ["html", "head", "script", "style", "link", "meta"].indexOf(
                tagOf(e2),
              ) >= 0
            )
              continue;
            ids.push(studioId(e2));
          }
        } catch (err) {
          return respond(d.requestId, false, null, "Некорректный CSS-селектор");
        }
        return respond(d.requestId, true, ids);
      }
      if (d.type === "getMatchingRules") {
        var el3 = resolve(d.id) || selected;
        if (!el3) return respond(d.requestId, false, null, "Элемент не выбран");
        return respond(d.requestId, true, matchingRules(el3));
      }
      if (d.type === "getElementInfo") {
        var el4 = resolve(d.id);
        if (!el4) return respond(d.requestId, false, null, "Элемент не найден");
        return respond(d.requestId, true, collectInfo(el4));
      }
      if (d.type === "runAudits") {
        return respond(d.requestId, true, runAudits());
      }
    } catch (e) {
      respond(d.requestId, false, null, String(e && e.message ? e.message : e));
    }
  }

  window.addEventListener("message", function (e) {
    var d = e.data;
    if (!d || d.source !== "studio-editor") return;
    if (
      d.type === "getOuterHTML" ||
      d.type === "getSelector" ||
      d.type === "querySelectorAll" ||
      d.type === "getMatchingRules" ||
      d.type === "getElementInfo" ||
      d.type === "runAudits" ||
      d.type === "previewSnapshot" ||
      d.type === "previewClick" ||
      d.type === "previewFill" ||
      d.type === "previewProbe" ||
      d.type === "previewCloseDialogs"
    ) {
      handleRequest(d);
      return;
    }
    if (d.type === "setMode") {
      mode = d.mode === "interact" ? "interact" : "select";
      if (mode === "interact") {
        hover = null;
        dragCandidate = null;
        dragging = null;
        showDrop(null);
        if (editingEl) commitInlineEdit(true);
        hideContextMenu();
      }
      refreshBoxes();
      post("mode", { mode: mode });
      return;
    }
    if (d.type === "setOverlay") {
      if (typeof d.showBoxModel === "boolean") showBoxModel = d.showBoxModel;
      refreshBoxes();
      return;
    }
    if (d.type === "selectById") {
      var el = resolve(d.id);
      if (el) select(el, !!d.additive);
      return;
    }
    if (d.type === "setSelection") {
      var list = [];
      (d.ids || []).forEach(function (id) {
        var e3 = resolve(id);
        if (e3) list.push(e3);
      });
      selectedList = list;
      selected = list[list.length - 1] || null;
      lastSelectedId = selected ? studioId(selected) : null;
      refreshBoxes();
      sendSelected();
      return;
    }
    if (d.type === "clearSelection") {
      clearSelection();
      return;
    }
    if (d.type === "refresh") {
      sendTree(true);
      sendSelected();
      return;
    }
    if (d.type === "navigate") {
      var target = String(d.path || "/");
      if (target.charAt(0) !== "/") target = "/" + target;
      if (d.hash !== false) {
        var targetHash = "#" + target;
        if (location.hash !== targetHash) {
          location.hash = target;
        } else {
          postRoute();
        }
      } else {
        try {
          history.pushState({}, "", target);
          window.dispatchEvent(new PopStateEvent("popstate"));
        } catch (e) {
          location.href = target;
        }
        postRoute();
      }
      return;
    }
    if (d.type === "apply") {
      var res = applyOp(d.op, d.id, d.payload || {});
      post("applyResult", {
        requestId: d.requestId,
        ok: res.ok,
        error: res.error,
      });
      return;
    }
  });

  function postRoute() {
    post("route", { hash: location.hash, path: location.pathname });
  }

  function init() {
    ensureOverlay();
    bindDomEvents();
    post("ready", {
      url: location.href,
      title: document.title,
      hash: location.hash,
      path: location.pathname,
    });
    window.addEventListener("hashchange", postRoute);
    window.addEventListener("popstate", postRoute);
    sendTree(true);
    var mo = null;
    if (window.MutationObserver && document.body) {
      var timer = null;
      mo = new MutationObserver(function () {
        if (dragging || resizing) return;
        clearTimeout(timer);
        timer = setTimeout(function () {
          connectedSelected();
          if (selected && !selected.isConnected) {
            var again = lastSelectedId ? resolve(lastSelectedId) : null;
            if (again) {
              selected = again;
              selectedList = [again];
              refreshBoxes();
              sendSelected();
            } else {
              selected = null;
              selectedList = [];
              refreshBoxes();
            }
          } else if (selected) {
            refreshBoxes();
          }
          sendTree(false);
        }, 350);
      });
      mo.observe(document.body, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ["class", "style", "id", "hidden"],
      });
    }
    setTimeout(function () {
      sendTree(true);
    }, 800);
    setTimeout(function () {
      sendTree(true);
    }, 2500);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
