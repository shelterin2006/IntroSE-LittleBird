import { useId, useState } from "react";
import { Field } from "../../shared/field";
import type { DraftGroup, MediaCandidate } from "./content-api";

const formats: Record<number, string[]> = {
  1: ["PHOTO_DESCRIPTION"], 2: ["QUESTION_RESPONSE"], 3: ["CONVERSATION"],
  4: ["SHORT_TALK"], 5: ["SENTENCE_COMPLETION"], 6: ["TEXT_COMPLETION"],
  7: ["SINGLE_PASSAGE", "DOUBLE_PASSAGE", "TRIPLE_PASSAGE"],
};

function formatRequirementHint(part: number, format: string): string {
  switch (part) {
    case 1:
      return "Requires 1 question (4 options A–D), 1 photo, and 1 audio.";
    case 2:
      return "Requires 1 question (3 options A–C) and 1 audio.";
    case 3:
      return "Requires 3 questions (4 options A–D) and 1 audio (optional graphic).";
    case 4:
      return "Requires 3 questions (4 options A–D) and 1 audio (optional graphic).";
    case 5:
      return "Requires 1 question (4 options A–D).";
    case 6:
      return "Requires 4 questions (4 options A–D) and 1 passage/document.";
    case 7:
      if (format === "DOUBLE_PASSAGE") return "Requires 2 documents and questions (4 options A–D).";
      if (format === "TRIPLE_PASSAGE") return "Requires 3 documents and questions (4 options A–D).";
      return "Requires 1 document and questions (4 options A–D).";
    default:
      return "";
  }
}

function moveEarlier<T>(items: T[], index: number): T[] {
  const order = [...items];
  order.splice(index - 1, 2, order[index]!, order[index - 1]!);
  return order;
}

export function GroupBuilder({ part, groups, questions, assets, onChange }: {
  part: number;
  groups: DraftGroup[];
  questions: { id: string; position: number }[];
  assets: MediaCandidate[];
  onChange: (value: DraftGroup[]) => void;
}) {
  function update(index: number, value: DraftGroup) {
    onChange(groups.map((group, i) => i === index ? value : group));
  }
  const groupFormats = formats[part] ?? [];
  return <div className="draft-group-builder">
    {groups.map((group, index) => <GroupFields key={group.id} index={index} group={group} groupFormats={groupFormats}
      questions={questions.filter(({ id }) => !groups.some((other) => other.id !== group.id && other.questionIds.includes(id)))}
      assets={assets} change={(value) => update(index, value)} moveUp={index > 0 ? () => onChange(moveEarlier(groups, index)) : undefined}
      remove={() => onChange(groups.filter((other) => other.id !== group.id))} />)}
    <div className="actions actions-inline">
      <button className="btn" type="button" onClick={() => {
        const format = groupFormats[0];
        if (format) onChange([...groups, { id: crypto.randomUUID(), version: 1, toeicPart: part, format, questionIds: [], resources: [] }]);
      }}>Add group</button>
    </div>
  </div>;
}

function GroupFields({ index, group, groupFormats, questions, assets, change, moveUp, remove }: {
  index: number;
  group: DraftGroup;
  groupFormats: string[];
  questions: { id: string; position: number }[];
  assets: MediaCandidate[];
  change: (next: DraftGroup) => void;
  moveUp?: () => void;
  remove: () => void;
}) {
  const fieldId = useId();
  const [question, setQuestion] = useState("");
  const [assetIndex, setAssetIndex] = useState("");
  const availableAssets = assets.filter((asset) => !group.resources.some((row) => row.id === asset.id && row.version === asset.version));
  const hint = formatRequirementHint(group.toeicPart, group.format);
  return <fieldset className="draft-group-card">
    <legend>Group {index + 1}</legend>
    {hint && <p className="field-hint">{hint}</p>}
    <div className="draft-group-controls">
      <div className="inline-actions draft-group-picker">
        <Field id={`${fieldId}-format`} label="Format">
          <select id={`${fieldId}-format`} value={group.format} onChange={(event) => change({ ...group, id: crypto.randomUUID(), version: 1, format: event.target.value })}>
            {groupFormats.map((format) => <option key={format} value={format}>{format.replaceAll("_", " ")}</option>)}
          </select>
        </Field>
        {moveUp && <button className="btn btn-small" type="button" onClick={moveUp}>Move group earlier</button>}
        <button className="btn btn-small btn-danger" type="button" onClick={remove}>Remove group</button>
      </div>
      {group.questionIds.length > 0 && (
        <ol className="draft-publication-list" aria-label="Question order">
          {group.questionIds.map((id, position) => (
            <li key={id}>
              <div className="inline-actions">
                <span>Question {questions.find((q) => q.id === id)?.position ?? id}</span>
                {position > 0 && <button className="btn btn-small" type="button" onClick={() => change({ ...group, questionIds: moveEarlier(group.questionIds, position) })}>Move question {position + 1} earlier</button>}
                <button className="btn btn-small btn-danger" type="button" onClick={() => change({ ...group, questionIds: group.questionIds.filter((item) => item !== id) })}>Remove question</button>
              </div>
            </li>
          ))}
        </ol>
      )}
      <div className="inline-actions draft-group-picker">
        <Field id={`${fieldId}-question`} label="Question">
          <select id={`${fieldId}-question`} value={question} onChange={(event) => setQuestion(event.target.value)}>
            <option value="">Choose question</option>
            {questions.filter(({ id }) => !group.questionIds.includes(id)).map((q) => <option key={q.id} value={q.id}>Question {q.position}</option>)}
          </select>
        </Field>
        <button className="btn" type="button" disabled={!question} onClick={() => {
          if (questions.some((item) => item.id === question) && !group.questionIds.includes(question)) change({ ...group, questionIds: [...group.questionIds, question] });
          setQuestion("");
        }}>Append question</button>
      </div>
      {group.resources.length > 0 && (
        <ol className="draft-publication-list" aria-label="Resource order">
          {group.resources.map((resource, resourceIndex) => (
            <li key={resource.id + "@" + resource.version}>
              <div className="inline-actions">
                <span>{assets.find((asset) => asset.id === resource.id && asset.version === resource.version)?.description ?? resource.role}</span>
                {resourceIndex > 0 && <button className="btn btn-small" type="button" onClick={() => change({ ...group, resources: moveEarlier(group.resources, resourceIndex).map((row, i) => ({ ...row, position: i + 1 })) })}>Move resource {resourceIndex + 1} earlier</button>}
                <button className="btn btn-small btn-danger" type="button" onClick={() => change({ ...group, resources: group.resources.filter((_, i) => i !== resourceIndex).map((row, i) => ({ ...row, position: i + 1 })) })}>Remove resource</button>
              </div>
            </li>
          ))}
        </ol>
      )}
      <div className="inline-actions draft-group-picker">
        <Field id={`${fieldId}-resource`} label="Existing resource">
          <select id={`${fieldId}-resource`} value={assetIndex} onChange={(event) => setAssetIndex(event.target.value)}>
            <option value="">Choose resource</option>
            {availableAssets.map((asset, i) => <option key={asset.id + "@" + asset.version} value={i}>{asset.description ?? asset.role}</option>)}
          </select>
        </Field>
        <button className="btn" type="button" disabled={assetIndex === ""} onClick={() => {
          const asset = availableAssets[Number(assetIndex)];
          if (asset) change({ ...group, resources: [...group.resources, { id: asset.id, version: asset.version, role: asset.role, position: group.resources.length + 1 }] });
          setAssetIndex("");
        }}>Append resource</button>
      </div>
    </div>
  </fieldset>;
}
