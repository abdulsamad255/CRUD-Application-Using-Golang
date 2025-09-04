"use strict";
// In-memory store
let items = [];
let nextId = 1;
// Get DOM elements with proper typing
const itemList = document.getElementById("item-list");
const form = document.getElementById("item-form");
const titleEl = document.getElementById("title");
const descEl = document.getElementById("description");
// Fetch items (mock async)
async function fetchItems() {
    renderItems();
}
// Render items
function renderItems() {
    itemList.innerHTML = "";
    items.forEach((item) => {
        const li = document.createElement("li");
        li.className = "item";
        li.innerHTML = `
      <strong>${item.title}</strong> - ${item.description || ""}
      <button onclick="editItem(${item.id})">Edit</button>
      <button onclick="removeItem(${item.id})">Delete</button>
    `;
        itemList.appendChild(li);
    });
}
// Add item
function addItem(item) {
    items.push(item);
    renderItems();
}
// Update item
function updateItem(id, updated) {
    items = items.map((it) => (it.id === id ? updated : it));
    renderItems();
}
// Edit item (populate form)
function editItem(id) {
    const item = items.find((it) => it.id === id);
    if (!item)
        return;
    titleEl.value = item.title;
    descEl.value = item.description || "";
    // When editing, override form submit
    form.onsubmit = (e) => {
        e.preventDefault();
        item.title = titleEl.value.trim();
        item.description = descEl.value.trim();
        updateItem(id, item);
        form.reset();
        form.onsubmit = handleSubmit; // restore
    };
}
// Remove item
function removeItem(id) {
    items = items.filter((it) => it.id !== id);
    renderItems();
}
// Handle submit (add new)
function handleSubmit(e) {
    e.preventDefault();
    const newItem = {
        id: nextId++,
        title: titleEl.value.trim(),
        description: descEl.value.trim(),
    };
    addItem(newItem);
    form.reset();
}
// Attach event
form.addEventListener("submit", handleSubmit);
// Load items initially
fetchItems();
// Expose functions globally so inline onclick works
window.editItem = editItem;
window.removeItem = removeItem;
