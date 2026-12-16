const form = document.querySelector(".document-form");
const preview = form.querySelector(".preview-paper");
const previewTemplate = form.querySelector("[data-preview-template]");
const previewTitle = form.querySelector("[data-preview-title]");
const previewTopic = form.querySelector("[data-preview-topic]");
const previewDiscipline = form.querySelector("[data-preview-discipline]");
const previewFields = form.querySelectorAll("[data-preview-field]");
const sectionFields = form.querySelectorAll("[data-section-layouts]");
const previewFirst = form.querySelector("[data-preview-first]");
const previewSecond = form.querySelector("[data-preview-second]");

function refreshPreview() {
  const template = form.querySelector('input[name="template"]:checked');
  if (template) {
    preview.classList.toggle("preview-paper-compact", template.dataset.cover !== "true");
    previewTemplate.textContent = template.dataset.templateName;
    const number = form.elements.work_number.value.trim();
    previewTitle.textContent = template.dataset.title + (number ? " №\u00a0" + number : "");
    const titles = [];
    for (const section of sectionFields) {
      section.hidden = !section.dataset.sectionLayouts.split(" ").includes(template.value);
      section.querySelector("[data-section-optional]").hidden =
        section.dataset.requiredLayouts.split(" ").includes(template.value);
      if (!section.hidden) {
        titles.push(section.querySelector("label").firstChild.textContent.trim());
      }
    }
    previewFirst.textContent = titles[0] || "";
    previewSecond.textContent = titles[1] || "";
  }
  previewTopic.textContent = form.elements.topic.value.trim() || "Тема работы";
  previewDiscipline.textContent = form.elements.discipline.value.trim() || "Дисциплина";
  for (const field of previewFields) {
    field.textContent = form.elements[field.dataset.previewField].value.trim();
    field.hidden = field.textContent === "";
  }
}

form.addEventListener("input", refreshPreview);
refreshPreview();
