"use strict";

const byId = (id) => document.getElementById(id);
const make = (tag, className = "", text = "") => {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text) node.textContent = text;
  return node;
};
const field = (key, label, options = {}) => ({ key, label, ...options });
const choice = (value, label) => ({ value, label });
const options = (...values) => values.map((value) => choice(value, value));
const dropdown = (key, label, values) => field(key, label, { type: "select", values });
const number = (key, label, min = 0) => field(key, label, { type: "number", min });
const area = (key, label, placeholder = "") => field(key, label, { type: "textarea", placeholder, wide: true });

const identity = [
  field("university", "Университет", {wide: true, placeholder: "Астраханский государственный университет им. В. Н. Татищева"}),
  field("faculty", "Факультет"), field("department", "Кафедра"),
  field("discipline", "Название дисциплины", {wide: true, placeholder: "Например, Базы данных"}),
  field("author", "Составитель"), field("city", "Город"),
  number("year", "Год составления", 1900), number("admissionYear", "Год приёма", 1900),
];
const degree = [
  field("directionCode", "Код направления", {placeholder: "Например, 09.03.01"}),
  field("direction", "Направление подготовки"), field("profile", "Профиль"),
  dropdown("qualification", "Квалификация", options("Бакалавр", "Магистр", "Специалист")),
  dropdown("studyForm", "Форма обучения", options("Очная", "Очно-заочная", "Заочная")),
  number("course", "Курс", 1),
];
const objectives = [
  area("goals", "Цели освоения дисциплины", "Что студент сможет делать после освоения дисциплины"),
  area("tasks", "Задачи освоения дисциплины"),
  area("curriculumPart", "Место дисциплины в ОПОП", "Часть программы и связь с другими дисциплинами"),
  area("prerequisites", "Предшествующие дисциплины и подготовка"),
  area("subsequent", "Последующие дисциплины"),
];
const implementation = [
  area("methods", "Методические указания", "Организация занятий и самостоятельной работы"),
  area("equipment", "Материально-техническое обеспечение", "Аудитории, оборудование и условия работы"),
];
const hourFields = [
  number("lectures", "Лекции"), number("practice", "Практические"),
  number("lab", "Лабораторные"), number("independent", "Самостоятельная работа"),
  number("consultations", "Консультации"), number("attestation", "Контроль и аттестация"),
];
const workloadFields = [
  field("credits", "Зачётные единицы", {inputMode: "decimal", placeholder: "Например, 3"}),
  number("plannedHours", "Академические часы по плану"),
];
const groups = {
  competencies: {
    singular: "Компетенция", add: "Добавить компетенцию", fields: [
      field("code", "Код", {placeholder: "Например, ОПК-1"}), field("description", "Формулировка"),
      area("indicator", "Индикатор достижения"),
      area("know", "Знать"), area("can", "Уметь"), area("master", "Владеть"),
    ],
  },
  topics: {
    singular: "Тема", add: "Добавить тему", fields: [
      number("semester", "Семестр", 1), field("title", "Название темы"),
      area("content", "Содержание темы"), field("control", "Текущий контроль", {wide: true}),
    ],
  },
  assessments: {
    singular: "Оценочное мероприятие", add: "Добавить мероприятие", fields: [
      number("semester", "Семестр", 1),
      dropdown("kind", "Вид контроля", [
        choice("current", "Текущий контроль"), choice("intermediate", "Промежуточная аттестация"),
      ]),
      field("form", "Форма контроля", {wide: true, placeholder: "Например, тест, зачёт или экзамен"}),
      area("examples", "Примеры оценочных заданий"),
      area("criteria", "Критерии оценивания"),
    ],
  },
  resources: {
    singular: "Ресурс", add: "Добавить ресурс", fields: [
      dropdown("kind", "Вид ресурса", [
        choice("primary", "Основная литература"), choice("additional", "Дополнительная литература"),
        choice("electronic", "Электронный ресурс"), choice("software", "Программное обеспечение"),
      ]),
      field("title", "Наименование или библиографическое описание", {wide: true}),
      field("url", "Ссылка", {type: "url", wide: true, placeholder: "https://"}),
    ],
  },
};

const sections = [
  {id: "identity", name: "Реквизиты", title: "Титульный лист", description: "Данные об университете, дисциплине и образовательной программе.", fields: [...identity, ...degree]},
  {id: "objectives", name: "Цели и место в ОПОП", title: "Цели и место в ОПОП", description: "Укажите цели и задачи курса, а также его место в основной профессиональной образовательной программе.", fields: objectives},
  {id: "competencies", name: "Результаты обучения", title: "Компетенции и результаты", description: "Перенесите коды и индикаторы из ОПОП и уточните результаты обучения по дисциплине.", group: "competencies"},
  {id: "topics", name: "Учебный план и часы", title: "Тематический план", description: "Добавьте темы по семестрам. Часы в строках суммируются автоматически.", fields: workloadFields, group: "topics"},
  {id: "assessments", name: "Оценивание и ФОС", title: "Оценивание и ФОС", description: "Укажите формы контроля, примеры заданий фонда оценочных средств и критерии оценки.", group: "assessments"},
  {id: "resources", name: "Литература и ресурсы", title: "Литература и ресурсы", description: "Добавьте материалы, электронные ресурсы и программное обеспечение.", group: "resources"},
  {id: "implementation", name: "Обеспечение", title: "Обеспечение дисциплины", description: "Опишите, как организуется обучение и что нужно для проведения занятий.", fields: implementation},
];
const form = byId("program-form");
const nav = byId("section-nav");
const scalarFields = sections.flatMap((section) => section.fields ?? []);
let program = prepare();
let activeSection = 0;
let revision = 0;
let dirty = false;
let busy = false;
let drafts = [];
let draftListVersion = 0;
let llmAvailable = false;
let errors = {};

function initialFields(fields, values = {}) {
  return Object.fromEntries(fields.map(({key, type}) => [key, values[key] ?? (type === "number" ? 0 : "")]));
}

function groupFields(name) {
  const fields = groups[name].fields;
  return name === "topics" ? [...fields, ...hourFields] : fields;
}

function prepare(value = {}) {
  const normalized = { id: value.id || 0, updatedAt: value.updatedAt || "", ...initialFields(scalarFields, value) };
  for (const name of Object.keys(groups)) {
    normalized[name] = (value[name] ?? []).map((row) => initialFields(groupFields(name), row));
  }
  return normalized;
}

function valuesAt(path) {
  const [key, row, innerKey] = path.split(".");
  return innerKey === undefined ? program[key] : program[key]?.[Number(row)]?.[innerKey];
}

function setValue(path, value) {
  const [key, row, innerKey] = path.split(".");
  if (innerKey === undefined) program[key] = value;
  else program[key][Number(row)][innerKey] = value;
}

function action(label, className, handler) {
  const button = make("button", `button ${className}`, label);
  button.type = "button";
  button.addEventListener("click", handler);
  return button;
}

function renderField(definition, prefix = "") {
  const {key, label, type, wide, placeholder, min, inputMode, values} = definition;
  const path = prefix + key;
  const wrap = make("div", wide ? "field wide" : "field");
  const caption = make("label", "", label);
  caption.htmlFor = path;
  const control = make(type === "textarea" || type === "select" ? type : "input");
  control.id = path;
  control.name = path;
  let value = valuesAt(path);
  if (type === "select") {
    control.append(new Option("Выбрать", ""));
    if (value && !values.some((entry) => entry.value === value)) control.append(new Option(value, value));
    for (const entry of values) control.append(new Option(entry.label, entry.value));
  } else if (type === "textarea") {
    control.rows = 3;
  } else {
    control.type = type || "text";
    if (type === "number") {
      control.min = min;
      control.step = 1;
      if (!value) value = "";
    }
    if (inputMode) control.inputMode = inputMode;
  }
  if (placeholder) control.placeholder = placeholder;
  control.value = value ?? "";
  wrap.append(caption, control);
  if (errors[path]) {
    control.setAttribute("aria-invalid", "true");
    control.setAttribute("aria-describedby", path + "-error");
    const message = make("p", "field-error", errors[path]);
    message.id = path + "-error";
    wrap.append(message);
  }
  return wrap;
}

function renderFields(target, fields, prefix = "", className = "fields") {
  const grid = make("div", className);
  for (const definition of fields) grid.append(renderField(definition, prefix));
  target.append(grid);
}

function sumRow(row) {
  return hourFields.reduce((total, {key}) => total + (row[key] || 0), 0);
}

function renderHours() {
  const summary = byId("hours-summary");
  if (!summary) return;
  const allocated = program.topics.reduce((total, row) => total + sumRow(row), 0);
  const planned = program.plannedHours;
  const difference = planned - allocated;
  let label = "Укажите часы по учебному плану";
  if (planned > 0) {
    label = difference === 0 ? `По плану ${planned} ч. Часы сходятся` :
      difference > 0 ? `По плану ${planned} ч. Осталось распределить ${difference} ч` :
        `По плану ${planned} ч. Превышение на ${-difference} ч`;
  }
  const head = make("div", "hours-head");
  head.append(
    make("p", "hours-title", `Распределено ${allocated} ч`),
    make("p", planned > 0 && difference !== 0 ? "hours-comparison mismatch" : "hours-comparison", label),
  );
  const breakdown = make("div", "hours-breakdown");
  for (const {key, label} of hourFields) {
    const value = program.topics.reduce((sum, row) => sum + (row[key] || 0), 0);
    const item = make("span", "", label + " ");
    item.append(make("b", "", String(value)));
    breakdown.append(item);
  }
  const semesters = new Map();
  for (const row of program.topics) {
    if (row.semester > 0) semesters.set(row.semester, (semesters.get(row.semester) || 0) + sumRow(row));
  }
  summary.replaceChildren(head, breakdown);
  if (semesters.size) {
    const subtotal = make("div", "hours-breakdown");
    for (const [semester, value] of [...semesters.entries()].sort((a, b) => a[0] - b[0])) {
      const item = make("span", "", `${semester}-й семестр `);
      item.append(make("b", "", `${value} ч`));
      subtotal.append(item);
    }
    summary.append(subtotal);
  }
  program.topics.forEach((topic, index) => {
    const total = byId(`topic-total-${index}`);
    if (total) total.textContent = `Всего по теме ${sumRow(topic)} ч`;
  });
}

function renderRows(groupName) {
  const group = groups[groupName];
  if (groupName === "topics") {
    const summary = make("div", "hours-summary");
    summary.id = "hours-summary";
    summary.setAttribute("aria-label", "Распределение часов");
    form.append(summary);
  }
  program[groupName].forEach((row, index) => {
    const content = make("article", "repeat-card");
    const header = make("header", "repeat-top");
    header.append(make("h2", "", `${group.singular} ${index + 1}`));
    const remove = make("button", "remove-row", "Убрать строку");
    remove.type = "button";
    remove.setAttribute("aria-label", `Убрать строку ${index + 1}`);
    remove.addEventListener("click", () => {
      program[groupName].splice(index, 1);
      removeGroupErrors(groupName);
      markDirty();
      renderSection();
      byId("add-row").focus();
    });
    header.append(remove);
    content.append(header);
    const prefix = `${groupName}.${index}.`;
    renderFields(content, group.fields, prefix);
    if (groupName === "topics") {
      renderFields(content, hourFields, prefix, "hours-fields");
      const total = make("p", "topic-total");
      total.id = `topic-total-${index}`;
      content.append(total);
    }
    form.append(content);
  });
  const add = action(group.add, "button-secondary add-row", () => {
    const row = initialFields(groupFields(groupName));
    if (groupName === "assessments") row.kind = "current";
    if (groupName === "resources") row.kind = "primary";
    program[groupName].push(row);
    removeGroupErrors(groupName);
    markDirty();
    renderSection();
    byId(`${groupName}.${program[groupName].length - 1}.${group.fields[0].key}`)?.focus();
  });
  add.id = "add-row";
  form.append(add);
  renderHours();
}

function renderSection(focus = false) {
  const section = sections[activeSection];
  const title = byId("section-title");
  title.textContent = section.title;
  byId("section-description").textContent = section.description;
  form.replaceChildren();
  if (section.id === "objectives") {
    const assist = action("Предложить текст с LLM", "button-secondary assist-trigger", assistProgram);
    assist.setAttribute("data-network-action", "");
    assist.id = "assist-trigger";
    assist.hidden = !llmAvailable;
    assist.disabled = busy;
    form.append(assist);
  }
  if (section.fields?.length) {
    const panel = make("div", "form-sheet");
    renderFields(panel, section.fields);
    form.append(panel);
  }
  if (section.group) renderRows(section.group);
  const footer = byId("section-footer");
  footer.replaceChildren();
  if (activeSection > 0) {
    footer.append(action("Предыдущий раздел", "button-secondary", () => openSection(activeSection - 1)));
  }
  if (activeSection < sections.length - 1) {
    footer.append(action("Следующий раздел", "button-secondary", () => openSection(activeSection + 1)));
  }
  renderNav();
  if (focus) {
    title.focus({ preventScroll: true });
    title.scrollIntoView({ block: "start" });
  }
}

function sectionFor(key) {
  const group = key.split(".")[0];
  return sections.findIndex((section) =>
    section.group === group || section.fields?.some((item) => item.key === key),
  );
}

function renderNav() {
  const active = document.activeElement?.dataset?.navId;
  nav.replaceChildren();
  sections.forEach((section, index) => {
    const button = make("button", "section-link", section.name);
    button.type = "button";
    button.dataset.navId = section.id;
    if (index === activeSection) button.setAttribute("aria-current", "true");
    if (Object.keys(errors).some((key) => sectionFor(key) === index)) button.classList.add("has-errors");
    button.addEventListener("click", () => openSection(index));
    nav.append(button);
    if (active === section.id) button.focus({preventScroll: true});
  });
}

function openSection(index) {
  activeSection = index;
  renderSection(true);
}

function renderDrafts() {
  const list = byId("draft-list");
  list.replaceChildren();
  if (!drafts.length) {
    list.append(make("p", "", "Здесь появятся сохранённые программы."));
    return;
  }
  for (const draft of drafts) {
    const button = make("button", "draft-button");
    button.type = "button";
    button.disabled = busy;
    button.dataset.networkAction = "";
    button.append(make("span", "", draft.discipline || "Без названия"));
    if (draft.direction) button.append(make("small", "", draft.direction));
    if (draft.id === program.id) button.setAttribute("aria-current", "true");
    button.addEventListener("click", () => loadProgram(`/api/programs/${draft.id}`));
    list.append(button);
  }
}

function renderMeta() {
  byId("program-name").textContent = program.discipline || "Новая программа";
  byId("save-state").textContent = dirty ? "Есть несохранённые изменения" : program.id ? "Сохранённый черновик" : "Новый черновик";
}

function markDirty() {
  dirty = true;
  revision++;
  renderMeta();
}

function removeGroupErrors(group) {
  for (const key of Object.keys(errors)) {
    if (key === group || key.startsWith(group + ".")) delete errors[key];
  }
  displayErrors();
}

function showFeedback(message, isError = false, focus = true) {
  const panel = byId("feedback");
  panel.hidden = !message;
  panel.classList.toggle("error", isError);
  byId("feedback-message").textContent = message;
  if (!isError) byId("error-list").replaceChildren();
  if (message && focus) panel.scrollIntoView({block: "nearest"});
}

function displayErrors() {
  const list = byId("error-list");
  list.replaceChildren();
  for (const [key, message] of Object.entries(errors)) {
    const item = make("li");
    const section = sectionFor(key);
    if (section >= 0) {
      const button = make("button", "", message);
      button.type = "button";
      button.addEventListener("click", () => {
        openSection(section);
        (byId(key) ?? byId("add-row"))?.focus();
      });
      item.append(button);
    } else {
      item.textContent = message;
    }
    list.append(item);
  }
  if (!Object.keys(errors).length && byId("feedback").classList.contains("error")) showFeedback("");
}

function setBusy(next) {
  busy = next;
  for (const control of document.querySelectorAll(
    "[data-network-action], #new-program, #sample-program, #save-program, #export-program",
  )) control.disabled = next;
}

async function request(path, data) {
  const response = await fetch(path, data === undefined ? undefined : {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify(data),
  });
  if (response.ok) return response;
  let details;
  try { details = await response.json(); } catch { details = {}; }
  const error = new Error(details?.message || `Запрос завершился ошибкой (${response.status})`);
  error.fields = details?.errors;
  throw error;
}

function reportError(error) {
  if (error.fields && Object.keys(error.fields).length) {
    errors = error.fields;
    renderSection();
  }
  showFeedback(error instanceof TypeError ? "Сервис недоступен. Повторите попытку." : error.message, true);
  displayErrors();
}

async function operation(task) {
  if (busy) return;
  setBusy(true);
  try { await task(); } catch (error) { reportError(error); }
  finally { setBusy(false); }
}

function canReplace() {
  return !dirty || window.confirm("В программе есть несохранённые изменения. Продолжить?");
}

function install(next, example = false) {
  program = prepare(next);
  dirty = false;
  revision++;
  activeSection = 0;
  errors = {};
  showFeedback("");
  renderSection(true);
  renderDrafts();
  renderMeta();
  const query = program.id ? `?draft=${program.id}` : example ? "?sample=1" : "";
  history.replaceState(null, "", "/" + query);
}

async function loadProgram(url) {
  if (!canReplace()) return;
  const startingRevision = revision;
  await operation(async () => {
    const next = await (await request(url)).json();
    if (revision !== startingRevision) {
      showFeedback("Пока программа открывалась, вы изменили текущий черновик. Сохраните изменения и повторите.", true);
      return;
    }
    install(next, url === "/api/sample");
  });
}

function upsertDraft(result) {
  draftListVersion++;
  drafts = [result, ...drafts.filter((draft) => draft.id !== result.id)];
  renderDrafts();
}

async function saveProgram() {
  const startingRevision = revision;
  await operation(async () => {
    const saved = await (await request("/api/programs", program)).json();
    program.id = saved.id;
    program.updatedAt = saved.updatedAt;
    dirty = revision !== startingRevision;
    upsertDraft(saved);
    history.replaceState(null, "", `/?draft=${saved.id}`);
    renderMeta();
    showFeedback(dirty ? "Черновик сохранён. Есть более новые правки." : "Черновик сохранён", false, false);
  });
}

function exportName(header) {
  const match = header?.match(/filename\*=UTF-8''([^;]+)/i);
  if (match) {
    try { return decodeURIComponent(match[1]); } catch { /* use the current discipline */ }
  }
  const name = (program.discipline || "рабочая программа").replace(/[<>:"/\\|?*\p{Cc}]/gu, "").slice(0, 100);
  return `РПД — ${name}.docx`;
}

async function exportProgram() {
  await operation(async () => {
    const response = await request("/api/export", program);
    const objectURL = URL.createObjectURL(await response.blob());
    const link = document.createElement("a");
    link.href = objectURL;
    link.download = exportName(response.headers.get("Content-Disposition"));
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(objectURL), 1000);
    errors = {};
    for (const node of form.querySelectorAll("[aria-invalid]")) {
      node.removeAttribute("aria-invalid");
      node.removeAttribute("aria-describedby");
    }
    for (const node of form.querySelectorAll(".field-error")) node.remove();
    renderNav();
    showFeedback("Файл Word готов", false, false);
  });
}

const assistFields = [["goals", "Цели"], ["tasks", "Задачи"], ["methods", "Методические указания"]];
const dialog = byId("assist-dialog");
let proposals = {};
async function assistProgram() {
  await operation(async () => {
    proposals = await (await request("/api/assist", program)).json();
    const panel = byId("assist-proposals");
    panel.replaceChildren();
    for (const [key, label] of assistFields) {
      if (!proposals[key]) continue;
      const item = make("div", "proposal");
      const caption = make("label", "", label);
      const input = document.createElement("input");
      input.type = "checkbox";
      input.name = key;
      input.checked = false;
      caption.prepend(input);
      item.append(caption, make("p", "", proposals[key]));
      panel.append(item);
    }
    dialog.returnValue = "";
    dialog.showModal();
  });
}

dialog.addEventListener("close", () => {
  if (dialog.returnValue !== "apply") return;
  const selected = dialog.querySelectorAll('input[type="checkbox"]:checked');
  if (!selected.length) return;
  for (const input of selected) program[input.name] = proposals[input.name];
  markDirty();
  renderSection();
});

form.addEventListener("submit", (event) => event.preventDefault());
form.addEventListener("input", (event) => {
  const control = event.target;
  if (!control.name) return;
  const value = control.type === "number"
    ? (Number.isSafeInteger(control.valueAsNumber) ? control.valueAsNumber : 0)
    : control.value;
  setValue(control.name, value);
  markDirty();
  if (errors[control.name]) {
    delete errors[control.name];
    control.removeAttribute("aria-invalid");
    control.removeAttribute("aria-describedby");
    byId(control.name + "-error")?.remove();
    renderNav();
    displayErrors();
  }
  if (activeSection === 3) renderHours();
});

function newProgram() {
  if (!busy && canReplace()) install();
}
byId("new-program").addEventListener("click", newProgram);
document.querySelector(".brand").addEventListener("click", (event) => {
  if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
  event.preventDefault();
  newProgram();
});
byId("sample-program").addEventListener("click", () => loadProgram("/api/sample"));
byId("save-program").addEventListener("click", saveProgram);
byId("export-program").addEventListener("click", exportProgram);

renderSection();
renderDrafts();
renderMeta();
request("/api/programs")
  .then((response) => response.json())
  .then((result) => {
    if (draftListVersion === 0) {
      drafts = Array.isArray(result) ? result : [];
      renderDrafts();
    }
  })
  .catch(reportError);
request("/api/config")
  .then((response) => response.json())
  .then((config) => {
    llmAvailable = config.llmAvailable;
    const assist = byId("assist-trigger");
    if (assist) assist.hidden = !llmAvailable;
  })
  .catch(() => {});
const params = new URLSearchParams(location.search);
const storedDraft = params.get("draft");
if (storedDraft && /^[0-9]+$/.test(storedDraft)) loadProgram("/api/programs/" + storedDraft);
else if (params.get("sample") === "1") loadProgram("/api/sample");
