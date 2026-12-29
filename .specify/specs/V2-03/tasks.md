# Tasks: V2-03 — FE render bong bóng chat theo blocks

- [X] T001 `app/ui/src/composables/useChat.ts`: `ChatMessage.blocks?: MessageBlock[]`; `doSend`/`loadConversation` gán `blocks` (coi `null` → `undefined`)
- [X] T002 `app/ui/src/views/HoiDapView.vue`: helper `messageBlocks(m)`; đổi `filePanelIndex`/`filePanelTitle`/`filePanelContent` sang đọc theo block; template render theo `v-for messageBlocks(m)` cho nhánh assistant thường; xoá `stripChatPreamble`/`HR_LINE_RE` dead code
- [X] T003 [P] `app/ui/src/views/HoiDapView.spec.ts`: test nhiều block (text+file), nhiều file trong 1 câu trả lời, chỉ text không chip, hội thoại cũ không có `blocks` vẫn hiển thị đúng (fallback)
- [X] T004 Chạy `vue-tsc --noEmit` + `vitest run` (app/ui), chụp bằng chứng vào `.specify/specs/V2-03/evidence/testcases.md`
