// Define Item interface
interface Item {
  id: number;
  title: string;
  description?: string;
}

// In-memory store
let items: Item[] = [];
let nextId = 1;

// Get DOM elements with proper typing
const itemList = document.getElementById("item-list") as HTMLElement;
const form = document.getElementById("item-form") as HTMLFormElement;
const titleEl = document.getElementById("title") as HTMLInputElement;
const descEl = document.getElementById("description") as HTMLInputElement;

// Fetch items (mock async)
async function fetchItems(): Promise<void> {
  renderItems();
}

// Render items
function renderItems(): void {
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
function addItem(item: Item): void {
  items.push(item);
  renderItems();
}

// Update item
function updateItem(id: number, updated: Item): void {
  items = items.map((it) => (it.id === id ? updated : it));
  renderItems();
}

// Edit item (populate form)
function editItem(id: number): void {
  const item = items.find((it) => it.id === id);
  if (!item) return;

  titleEl.value = item.title;
  descEl.value = item.description || "";

  // When editing, override form submit
  form.onsubmit = (e: SubmitEvent) => {
    e.preventDefault();

    item.title = titleEl.value.trim();
    item.description = descEl.value.trim();

    updateItem(id, item);
    form.reset();
    form.onsubmit = handleSubmit; // restore
  };
}

// Remove item
function removeItem(id: number): void {
  items = items.filter((it) => it.id !== id);
  renderItems();
}

// Handle submit (add new)
function handleSubmit(e: SubmitEvent): void {
  e.preventDefault();

  const newItem: Item = {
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
(window as any).editItem = editItem;
(window as any).removeItem = removeItem;
