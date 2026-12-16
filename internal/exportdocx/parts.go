package exportdocx

import "encoding/xml"

const contentTypes = xml.Header + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`

const packageRelationships = xml.Header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const documentRelationships = xml.Header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
</Relationships>`

const styles = xml.Header + `<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:docDefaults>
  <w:rPrDefault>
    <w:rPr>
      <w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:eastAsia="Times New Roman" w:cs="Times New Roman"/>
      <w:sz w:val="24"/><w:szCs w:val="24"/><w:lang w:val="ru-RU"/>
    </w:rPr>
  </w:rPrDefault>
  <w:pPrDefault><w:pPr><w:widowControl/><w:spacing w:after="120" w:line="360" w:lineRule="auto"/></w:pPr></w:pPrDefault>
</w:docDefaults>
<w:style w:type="paragraph" w:default="1" w:styleId="Normal">
  <w:name w:val="Normal"/><w:qFormat/>
</w:style>
<w:style w:type="paragraph" w:styleId="Title">
  <w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/>
  <w:pPr><w:keepNext/><w:keepLines/><w:spacing w:after="180" w:line="276" w:lineRule="auto"/></w:pPr>
  <w:rPr><w:b/><w:sz w:val="36"/><w:szCs w:val="36"/></w:rPr>
</w:style>
<w:style w:type="paragraph" w:styleId="Topic">
  <w:name w:val="Тема работы"/><w:basedOn w:val="Title"/><w:next w:val="Metadata"/>
  <w:pPr><w:spacing w:after="240"/></w:pPr>
  <w:rPr><w:sz w:val="30"/><w:szCs w:val="30"/></w:rPr>
</w:style>
<w:style w:type="paragraph" w:styleId="Metadata">
  <w:name w:val="Реквизиты"/><w:basedOn w:val="Normal"/>
  <w:pPr><w:spacing w:after="60" w:line="300" w:lineRule="auto"/></w:pPr>
</w:style>
<w:style w:type="paragraph" w:styleId="Heading1">
  <w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/>
  <w:pPr><w:keepNext/><w:keepLines/><w:spacing w:before="240" w:after="80"/><w:outlineLvl w:val="0"/></w:pPr>
  <w:rPr><w:b/><w:sz w:val="28"/><w:szCs w:val="28"/></w:rPr>
</w:style>
<w:style w:type="paragraph" w:styleId="CoverInstitution">
  <w:name w:val="Реквизиты на титульном листе"/><w:basedOn w:val="Normal"/>
  <w:pPr><w:keepNext/><w:keepLines/><w:spacing w:after="60" w:line="276" w:lineRule="auto"/><w:jc w:val="center"/></w:pPr>
</w:style>
<w:style w:type="paragraph" w:styleId="CoverDiscipline">
  <w:name w:val="Дисциплина на титульном листе"/><w:basedOn w:val="Normal"/>
  <w:pPr><w:keepNext/><w:spacing w:before="1500" w:after="1200"/><w:jc w:val="center"/></w:pPr>
  <w:rPr><w:sz w:val="28"/><w:szCs w:val="28"/></w:rPr>
</w:style>
<w:style w:type="paragraph" w:styleId="CoverTitle">
  <w:name w:val="Заголовок на титульном листе"/><w:basedOn w:val="Title"/>
  <w:pPr><w:spacing w:after="300"/><w:jc w:val="center"/></w:pPr>
  <w:rPr><w:sz w:val="40"/><w:szCs w:val="40"/></w:rPr>
</w:style>
<w:style w:type="paragraph" w:styleId="CoverTopic">
  <w:name w:val="Тема на титульном листе"/><w:basedOn w:val="Topic"/>
  <w:pPr><w:keepNext w:val="0"/><w:jc w:val="center"/></w:pPr>
</w:style>
<w:style w:type="paragraph" w:styleId="PageTitle">
  <w:name w:val="Тема на новой странице"/><w:basedOn w:val="Title"/><w:next w:val="Metadata"/>
  <w:pPr><w:pageBreakBefore/></w:pPr>
</w:style>
</w:styles>`
