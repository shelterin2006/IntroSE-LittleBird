// Static offline TOEIC glossary for pre-filling common business/TOEIC words.
// Never calls any external AI API (per FG09 UC-VOC-01 static-data-only policy).

export interface StaticGlossaryEntry {
  word: string;
  partOfSpeech: string;
  meaningVi: string;
  ipa: string;
  definitionEn: string;
}

const STATIC_GLOSSARY: Record<string, StaticGlossaryEntry> = {
  invoice: {
    word: "invoice",
    partOfSpeech: "noun",
    meaningVi: "hóa đơn",
    ipa: "/ˈɪn.vɔɪs/",
    definitionEn: "A bill listing goods or services provided and the amount due.",
  },
  reimburse: {
    word: "reimburse",
    partOfSpeech: "verb",
    meaningVi: "hoàn tiền, bồi hoàn chi phí",
    ipa: "/ˌriː.ɪmˈbɜːrs/",
    definitionEn: "To pay back money spent on behalf of an organization.",
  },
  itinerary: {
    word: "itinerary",
    partOfSpeech: "noun",
    meaningVi: "lịch trình chuyến đi",
    ipa: "/aɪˈtɪn.ər.er.i/",
    definitionEn: "A planned route or schedule of a journey.",
  },
  deadline: {
    word: "deadline",
    partOfSpeech: "noun",
    meaningVi: "hạn chót",
    ipa: "/ˈded.laɪn/",
    definitionEn: "The latest time or date by which something should be completed.",
  },
  agenda: {
    word: "agenda",
    partOfSpeech: "noun",
    meaningVi: "chương trình nghị sự, lịch họp",
    ipa: "/əˈdʒen.də/",
    definitionEn: "A list of items to be discussed at a formal meeting.",
  },
  shipment: {
    word: "shipment",
    partOfSpeech: "noun",
    meaningVi: "lô hàng, sự vận chuyển hàng hóa",
    ipa: "/ˈʃɪp.mənt/",
    definitionEn: "A quantity of goods sent together to a destination.",
  },
  warranty: {
    word: "warranty",
    partOfSpeech: "noun",
    meaningVi: "giấy bảo hành",
    ipa: "/ˈwɔːr.ən.ti/",
    definitionEn: "A written guarantee promising to repair or replace a product.",
  },
  mandatory: {
    word: "mandatory",
    partOfSpeech: "adjective",
    meaningVi: "bắt buộc",
    ipa: "/ˈmæn.də.tɔːr.i/",
    definitionEn: "Required by law, rule, or policy.",
  },
  renovate: {
    word: "renovate",
    partOfSpeech: "verb",
    meaningVi: "cải tạo, nâng cấp",
    ipa: "/ˈren.ə.veɪt/",
    definitionEn: "To restore a building or space to a good state of repair.",
  },
  complimentary: {
    word: "complimentary",
    partOfSpeech: "adjective",
    meaningVi: "miễn phí, tặng kèm",
    ipa: "/ˌkɑːm.pləˈmen.tər.i/",
    definitionEn: "Given or supplied free of charge.",
  },
  quarterly: {
    word: "quarterly",
    partOfSpeech: "adjective",
    meaningVi: "hàng quý (mỗi 3 tháng)",
    ipa: "/ˈkwɔːr.tər.li/",
    definitionEn: "Occurring or produced once every three months.",
  },
  submit: {
    word: "submit",
    partOfSpeech: "verb",
    meaningVi: "nộp, đệ trình",
    ipa: "/səbˈmɪt/",
    definitionEn: "To present a document or proposal for review or approval.",
  },
  schedule: {
    word: "schedule",
    partOfSpeech: "noun",
    meaningVi: "lịch trình, thời khóa biểu",
    ipa: "/ˈskedʒ.uːl/",
    definitionEn: "A plan for carrying out tasks or events at specific times.",
  },
  budget: {
    word: "budget",
    partOfSpeech: "noun",
    meaningVi: "ngân sách",
    ipa: "/ˈbʌdʒ.ɪt/",
    definitionEn: "An estimate of income and expenditure for a set period.",
  },
  policy: {
    word: "policy",
    partOfSpeech: "noun",
    meaningVi: "chính sách, quy định",
    ipa: "/ˈpɑː.lə.si/",
    definitionEn: "A course or principle of action adopted by an organization.",
  },
  confirm: {
    word: "confirm",
    partOfSpeech: "verb",
    meaningVi: "xác nhận",
    ipa: "/kənˈfɜːrm/",
    definitionEn: "To establish the truth or correctness of something.",
  },
  supervisor: {
    word: "supervisor",
    partOfSpeech: "noun",
    meaningVi: "người giám sát, quản lý trực tiếp",
    ipa: "/ˈsuː.pər.vaɪ.zər/",
    definitionEn: "A person who directs and oversees the work of others.",
  },
  client: {
    word: "client",
    partOfSpeech: "noun",
    meaningVi: "khách hàng",
    ipa: "/ˈklaɪ.ənt/",
    definitionEn: "A person or organization using the services of a company.",
  },
};

export function lookupStaticGlossary(rawWord: string): StaticGlossaryEntry | null {
  const normalized = rawWord.trim().toLowerCase().replace(/^[^a-z]+|[^a-z]+$/g, "");
  if (!normalized) return null;
  return STATIC_GLOSSARY[normalized] ?? null;
}

/** Suggests a first recognizable static glossary word from a context sentence, if present. */
export function suggestWordFromContext(contextText: string): StaticGlossaryEntry | null {
  const tokens = contextText.split(/\s+/);
  for (const token of tokens) {
    const match = lookupStaticGlossary(token);
    if (match) return match;
  }
  return null;
}
