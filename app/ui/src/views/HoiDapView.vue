<script lang="ts" setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import SoraButton from '../components/sora-button/sora-button.vue'
import SoraSelect from '../components/sora-select/sora-select.vue'
import SoraTextarea from '../components/sora-textarea/sora-textarea.vue'
import SoraChatBubble from '../components/sora-chat-bubble/sora-chat-bubble.vue'
import SoraFileChip from '../components/sora-file-chip/sora-file-chip.vue'
import SoraChatErrorCard from '../components/sora-chat-error-card/sora-chat-error-card.vue'
import ContextUsageBadge from '../components/ContextUsageBadge.vue'
import SoraDragOverlay from '../components/sora-drag-overlay/sora-drag-overlay.vue'
import SoraMarkdownPreview from '../components/sora-markdown-preview/sora-markdown-preview.vue'
import SoraTabs, { type SoraTabItem } from '../components/sora-tabs/sora-tabs.vue'
import SoraSpinner from '../components/sora-spinner/sora-spinner.vue'
import ProcessingSteps from '../components/ProcessingSteps.vue'
import { useInsightPanel } from '../composables/useInsightPanel'
import { useFileDragOverlay } from '../composables/useFileDragOverlay'
import { useChat } from '../composables/useChat'
import { useSessionFiles } from '../composables/useSessionFiles'
import { useHighlights } from '../composables/useHighlights'
import { useConnections } from '../composables/useConnections'
import { useConversationHistory } from '../composables/useConversationHistory'
import { ExportMarkdownFile, ExportMarkdownContent, SelectFiles } from '../../bindings/sora-agent-studio/core/app'
import { BLOCK_TYPE_FILE, BLOCK_TYPE_TEXT, type MessageBlock } from '../shared/types'
import type { ChatMessage } from '../composables/useChat'

const { visible: insightVisible, toggle: toggleInsight, hide: hideInsight, show: showInsight } = useInsightPanel()

// F-06: file thật nạp qua IPC UploadFile, trạng thái đi theo event file:parsing-started/-done
const { files: sessionFiles, uploadFiles, uploadFilePaths } = useSessionFiles()

// A-06: chỉ số nổi bật thật cho file Excel mới nhất đã nạp xong trong phiên, thay số mock
const { cards: highlightCards, loading: highlightsLoading, error: highlightsError, analyze: analyzeHighlights } =
  useHighlights()

function excelFile() {
  return [...sessionFiles.value].reverse().find((f) => f.ext === 'XLSX' && f.status === 'done')
}

function refreshHighlights() {
  const file = excelFile()
  if (file) analyzeHighlights(file.id)
}

// V-05: panel bên phải dùng chung giữa "Chỉ số nổi bật" và nội dung file markdown (chip trong
// bong bóng chat) — chỉ 1 trong 2 mở tại một thời điểm. `filePanelIndex` = index trong `messages`
// của message đang mở (null = không mở panel file); `filePanelBlockIndex` = index của block
// "file" trong message đó (V2-03, null khi là khối markdownFile — không đi qua blocks).
const filePanelIndex = ref<number | null>(null)
const filePanelBlockIndex = ref<number | null>(null)

function openFilePanel(i: number, blockIndex: number | null = null) {
  hideInsight()
  filePanelIndex.value = i
  filePanelBlockIndex.value = blockIndex
}

function closeFilePanel() {
  filePanelIndex.value = null
  filePanelBlockIndex.value = null
}

// V2-03: câu trả lời AI nhận từ BE theo cấu trúc block (text/file, V2-02); message local-only
// chưa có `blocks` (bong bóng đang stream, user message) suy ra 1 block text từ `content`.
function messageBlocks(m: ChatMessage): MessageBlock[] {
  if (m.blocks && m.blocks.length > 0) return m.blocks
  return [{ type: BLOCK_TYPE_TEXT, content: m.content }]
}

// V-07: width panel bên phải co giãn được bằng cách kéo handle ở cạnh trái — chỉ giữ trong
// phiên làm việc hiện tại (không persist), đủ theo spec.
const INSIGHT_MIN_WIDTH = 240
const INSIGHT_MAX_WIDTH = 640
const insightWidth = ref(300)

function startInsightResize(e: MouseEvent) {
  const startX = e.clientX
  const startWidth = insightWidth.value

  function onMouseMove(ev: MouseEvent) {
    const next = startWidth - (ev.clientX - startX)
    insightWidth.value = Math.min(Math.max(next, INSIGHT_MIN_WIDTH), INSIGHT_MAX_WIDTH)
  }

  function onMouseUp() {
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
  }

  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
}

// V-05/V2-03: panel hiện nội dung của khối markdownFile (D-05) hoặc của đúng block "file" đang
// mở trong câu trả lời AI (V2-03, thay generatedFile + stripChatPreamble của V-06).
function filePanelTitle(): string {
  const m = messages.value[filePanelIndex.value!]
  if (m.markdownFile) return markdownFileName(m.markdownFile.name)
  if (filePanelBlockIndex.value === null) return ''
  return messageBlocks(m)[filePanelBlockIndex.value]?.filename ?? ''
}

function filePanelContent(): string {
  const m = messages.value[filePanelIndex.value!]
  if (m.markdownFile) return m.markdownFile.content
  if (filePanelBlockIndex.value === null) return ''
  return messageBlocks(m)[filePanelBlockIndex.value]?.content ?? ''
}

function showInsightPanel() {
  filePanelIndex.value = null
  showInsight()
  refreshHighlights()
}

function toggleInsightPanel() {
  const wasVisible = insightVisible.value
  filePanelIndex.value = null
  toggleInsight()
  if (!wasVisible) refreshHighlights()
}

// M-08: gửi/nhận câu hỏi tự do qua IPC thật, thay mock của M-01
// D-05: nhận sessionFiles để trả lời cục bộ cho ý định "xem markdown" qua GetOrConvert
const {
  conversationId,
  messages,
  sending,
  error: chatError,
  errorKind: chatErrorKind,
  contextUsage,
  processingSteps,
  hasMore,
  loadingConversation,
  loadingMore,
  send,
  retry: retryChat,
  loadConversation,
  loadMoreHistory,
  reset: resetChat,
} = useChat(sessionFiles)
const draft = ref('')

// R-15: "Lịch sử hội thoại" + nút "Phiên hỏi đáp mới" đã chuyển lên AppShell (cấp menu chính);
// ở đây chỉ còn việc mở đúng hội thoại/reset khi AppShell báo qua state dùng chung.
const { activeConversationId, pendingConversationId, pendingNonce, newSessionNonce, loadHistory, historyItems } =
  useConversationHistory()
onMounted(loadHistory)
watch(conversationId, (id) => { activeConversationId.value = id }, { immediate: true })

// H-02: tiêu đề khung chat theo đúng hội thoại đang mở (historyItems đã có title từ BE, H-01
// sửa title không còn vỡ ký tự); hội thoại mới/chưa lưu → tiêu đề mặc định.
const conversationTitle = computed(
  () => historyItems.value.find((c) => c.id === conversationId.value)?.title || 'Phiên hỏi đáp mới',
)

// R-15: AppShell có thể tăng pendingNonce trước khi HoiDapView mount (bấm lịch sử từ màn khác,
// điều hướng sang mới mount) — nên vừa xử lý khi mount (nếu còn pending), vừa khi nonce đổi lúc
// đã mount sẵn (đang ở Hỏi đáp, bấm lại 1 mục khác).
async function consumePendingConversation() {
  if (pendingConversationId.value === null) return
  const id = pendingConversationId.value
  pendingConversationId.value = null
  await loadConversation(id)
}
onMounted(consumePendingConversation)
watch(pendingNonce, consumePendingConversation)
watch(newSessionNonce, () => {
  resetChat()
})

// A-05: file đã nạp xong trong phiên, chọn làm ngữ cảnh cho câu hỏi tiếp theo ("" = chat tự do).
const selectedFileId = ref('')
const doneFiles = computed(() => sessionFiles.value.filter((f) => f.status === 'done'))
// R-13: không còn mục "Không dùng file (chat tự do)" tường minh; dropdown chỉ hiện khi có file,
// hành vi chat tự do giữ nguyên qua selectedFileId mặc định "".
const fileContextOptions = computed(() =>
  doneFiles.value.map((f) => ({ value: String(f.id), label: f.name })),
)

function markdownFileName(name: string): string {
  const i = name.lastIndexOf('.')
  return `${i === -1 ? name : name.slice(0, i)}.md`
}

function downloadMarkdown(file: { id: number; name: string }) {
  ExportMarkdownFile(file.id, markdownFileName(file.name)).catch(() => {})
}

// V-04/V-06/V2-03: tải nội dung markdown của câu trả lời AI tự sinh (không gắn fileID nào trong
// DB), khác downloadMarkdown(file) ở trên (D-05, theo fileID đã convert). Nội dung/tên file lấy
// thẳng từ block "file" (V2-03) — không còn cần tách câu dẫn chat khỏi nội dung thật bằng dòng
// gạch ngang (V-04) vì giờ đoạn dẫn và file kết quả đã là 2 block riêng biệt.
function downloadMarkdownContent(content: string, fileName: string) {
  ExportMarkdownContent(content, fileName).catch(() => {})
}

// V-03: toggle preview/mã nguồn độc lập theo từng khối markdownFile. `m.id` luôn là 0 (chưa lưu
// vào lịch sử), nên dùng index trong `messages` làm key thay vì id.
const markdownViewTabs: SoraTabItem[] = [
  { key: 'preview', label: 'Preview' },
  { key: 'source', label: 'Mã nguồn' },
]
const markdownViewModes = ref<Record<number, string>>({})
function markdownViewMode(index: number): string {
  return markdownViewModes.value[index] ?? 'preview'
}

async function submit() {
  const text = draft.value
  draft.value = ''
  const wasNew = conversationId.value === 0
  await send(text, selectedFileId.value ? Number(selectedFileId.value) : 0)
  if (wasNew && conversationId.value !== 0) await loadHistory()
}

function bubbleRole(role: string): 'user' | 'assistant' {
  return role === 'assistant' ? 'assistant' : 'user'
}

// R-08: chỉ render markdown cho câu trả lời AI; nội dung từ model không đáng tin, luôn sanitize trước khi v-html
function renderMarkdown(content: string): string {
  return DOMPurify.sanitize(marked.parse(content, { async: false }))
}

// R-12: tự cuộn khung chat xuống đáy khi đang stream, trừ khi người dùng đã chủ động cuộn lên xem lại
const chatRef = ref<HTMLElement>()
const NEAR_BOTTOM_PX = 80
function isNearBottom(el: HTMLElement): boolean {
  return el.scrollHeight - el.scrollTop - el.clientHeight < NEAR_BOTTOM_PX
}
watch(
  () => [messages.value.length, messages.value[messages.value.length - 1]?.content],
  async () => {
    const el = chatRef.value
    if (!el || !isNearBottom(el)) return
    await nextTick()
    el.scrollTop = el.scrollHeight
  },
)

// PG-02: cuộn lên đầu khung chat → tải thêm tin nhắn cũ hơn (nếu còn), giữ nguyên vị trí
// xem hiện tại (không nhảy) bằng cách bù lại đúng phần chiều cao vừa chèn thêm ở trên.
const NEAR_TOP_PX = 40
async function onChatScroll() {
  const el = chatRef.value
  if (!el || !hasMore.value || loadingMore.value) return
  if (el.scrollTop > NEAR_TOP_PX) return
  const scrollTopBefore = el.scrollTop
  const scrollHeightBefore = el.scrollHeight
  await loadMoreHistory()
  await nextTick()
  el.scrollTop = scrollTopBefore + (el.scrollHeight - scrollHeightBefore)
}

const { isDragging, onDragEnter, onDragOver, onDragLeave, onDrop } = useFileDragOverlay(uploadFiles)

// R-14: dialog chọn file native của Wails (runtime.OpenMultipleFilesDialog ở Go) thay
// cho input HTML type=file — tránh app tự đóng khi hủy hộp thoại trên một số bản
// WebKitGTK. Hủy/đóng hộp thoại trả về mảng rỗng, không phải lỗi.
async function openFilePicker() {
  const paths = (await SelectFiles().catch(() => [])) ?? []
  if (paths.length) uploadFilePaths(paths)
}

// R-02: danh sách kết nối thật từ Cài đặt (S-03/S-05), thay 3 model mock cũ.
const { connections, refresh: refreshConnections, setDefault: setDefaultConnection } = useConnections()
onMounted(() => {
  refreshConnections()
})
const modelOptions = computed(() =>
  connections.value.map((c) => ({ value: String(c.id), label: c.name })),
)
const defaultConnectionId = computed(() => {
  const def = connections.value.find((c) => c.isDefault)
  return def ? String(def.id) : ''
})
function onModelSelect(id: string) {
  if (id) setDefaultConnection(Number(id))
}

</script>

<template>
  <div class="sora-view sora-view--hoi-dap">
    <section class="sora-hoi-dap__main">
      <header class="sora-hoi-dap__header">
        <div class="sora-hoi-dap__title">{{ conversationTitle }}</div>
        <context-usage-badge class="sora-hoi-dap__context-usage" :used="contextUsage.used" :total="contextUsage.total" />
        <button
          type="button"
          class="sora-hoi-dap__insight-toggle"
          :class="{ 'sora-hoi-dap__insight-toggle--active': insightVisible }"
          @click="toggleInsightPanel"
        >
          Chỉ số nổi bật
        </button>
        <sora-select
          class="sora-hoi-dap__model-select"
          aria-label="Chọn model AI"
          :model-value="defaultConnectionId"
          :options="modelOptions"
          @update:model-value="onModelSelect"
        />
      </header>

      <div
        class="sora-hoi-dap__body"
        @dragenter="onDragEnter"
        @dragover="onDragOver"
        @dragleave="onDragLeave"
        @drop="onDrop"
      >
        <sora-drag-overlay v-if="isDragging" />
        <div v-if="loadingConversation" class="sora-hoi-dap__chat-loading">
          <SoraSpinner />
        </div>
        <div v-else ref="chatRef" class="sora-hoi-dap__chat" @scroll="onChatScroll">
          <div v-if="loadingMore" class="sora-hoi-dap__chat-loading-more">
            <SoraSpinner />
          </div>
          <sora-chat-bubble
            v-for="(m, i) in messages"
            :key="m.id !== 0 ? m.id : `tmp-${i}`"
            :role="bubbleRole(m.role)"
          >
            <template v-if="m.role === 'assistant' && !m.markdownFile && !m.crawledPage">
              <template v-for="(b, bi) in messageBlocks(m)" :key="bi">
                <template v-if="b.type === BLOCK_TYPE_FILE">
                  <button type="button" class="sora-hoi-dap__file-chip-trigger" @click="openFilePanel(i, bi)">
                    <sora-file-chip :name="b.filename ?? ''" ext="MD" :removable="false" />
                  </button>
                  <button type="button" class="sora-hoi-dap__insight-link" @click="downloadMarkdownContent(b.content, b.filename ?? '')">
                    Tải file .md
                  </button>
                </template>
                <div v-else class="sora-hoi-dap__markdown" v-html="renderMarkdown(b.content)" />
              </template>
            </template>
            <template v-else-if="m.role === 'assistant'">
              <div class="sora-hoi-dap__markdown" v-html="renderMarkdown(m.content)" />
            </template>
            <template v-else>{{ m.content }}</template>
            <template v-if="m.markdownFile">
              <div v-if="m.markdownFile.error" class="sora-hoi-dap__chat-error">{{ m.markdownFile.error }}</div>
              <template v-else>
                <button
                  type="button"
                  class="sora-hoi-dap__file-chip-trigger"
                  @click="openFilePanel(i)"
                >
                  <sora-file-chip :name="markdownFileName(m.markdownFile.name)" ext="MD" :removable="false" />
                </button>
                <button
                  type="button"
                  class="sora-hoi-dap__insight-link"
                  @click="downloadMarkdown(m.markdownFile)"
                >
                  Tải file .md
                </button>
              </template>
            </template>
            <template v-else-if="m.crawledPage">
              <div class="sora-hoi-dap__crawled-label">
                Nội dung đã lấy từ <code>{{ m.crawledPage.url }}</code>
              </div>
              <sora-tabs
                class="sora-hoi-dap__markdown-tabs"
                :items="markdownViewTabs"
                :active-key="markdownViewMode(i)"
                @update:active-key="markdownViewModes[i] = $event"
              />
              <sora-markdown-preview
                v-if="markdownViewMode(i) === 'preview'"
                class="sora-hoi-dap__markdown-block"
                :source="m.crawledPage.content"
              />
              <pre v-else class="sora-hoi-dap__markdown-block sora-hoi-dap__markdown-block--source">{{ m.crawledPage.content }}</pre>
            </template>
            <button
              v-if="m.role === 'assistant' && !m.markdownFile && i === messages.length - 1"
              type="button"
              class="sora-hoi-dap__insight-link"
              @click="showInsightPanel"
            >
              Xem chỉ số nổi bật →
            </button>
          </sora-chat-bubble>
          <ProcessingSteps v-if="sending" :steps="processingSteps" />
          <sora-chat-error-card
            v-if="chatErrorKind"
            :kind="chatErrorKind"
            :message="chatError ?? undefined"
            @retry="retryChat"
          />
        </div>

        <aside
          v-if="insightVisible || filePanelIndex !== null"
          class="sora-hoi-dap__insight"
          :style="{ width: `${insightWidth}px` }"
        >
          <div
            class="sora-hoi-dap__insight-resize-handle"
            @mousedown="startInsightResize"
          />
          <template v-if="filePanelIndex !== null">
            <div class="sora-hoi-dap__insight-header">
              <div class="sora-hoi-dap__insight-title">{{ filePanelTitle() }}</div>
              <button type="button" aria-label="Đóng" class="sora-hoi-dap__insight-close" @click="closeFilePanel">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M18 6 6 18M6 6l12 12" />
                </svg>
              </button>
            </div>
            <sora-tabs
              class="sora-hoi-dap__markdown-tabs"
              :items="markdownViewTabs"
              :active-key="markdownViewMode(filePanelIndex)"
              @update:active-key="markdownViewModes[filePanelIndex] = $event"
            />
            <sora-markdown-preview
              v-if="markdownViewMode(filePanelIndex) === 'preview'"
              class="sora-hoi-dap__markdown-block"
              :source="filePanelContent()"
            />
            <pre v-else class="sora-hoi-dap__markdown-block sora-hoi-dap__markdown-block--source">{{ filePanelContent() }}</pre>
          </template>
          <template v-else>
            <div class="sora-hoi-dap__insight-header">
              <div class="sora-hoi-dap__insight-title">Chỉ số nổi bật</div>
              <button type="button" aria-label="Đóng" class="sora-hoi-dap__insight-close" @click="hideInsight">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M18 6 6 18M6 6l12 12" />
                </svg>
              </button>
            </div>
            <div class="sora-hoi-dap__insight-meta">
              <span class="sora-hoi-dap__insight-auto">AI tự động tạo</span>
              <button
                type="button"
                class="sora-hoi-dap__insight-refresh"
                :disabled="highlightsLoading"
                @click="refreshHighlights"
              >
                Phân tích lại
              </button>
            </div>
            <div v-if="highlightsLoading" class="sora-hoi-dap__insight-card">Đang phân tích...</div>
            <template v-else-if="highlightsError">
              <div class="sora-hoi-dap__chat-error">{{ highlightsError }}</div>
            </template>
            <div v-else-if="highlightCards.length === 0" class="sora-hoi-dap__insight-card">
              Chưa có file Excel nào trong phiên để phân tích.
            </div>
            <template v-else>
              <div v-for="(card, ci) in highlightCards" :key="ci" class="sora-hoi-dap__insight-card">
                <div class="sora-hoi-dap__insight-card-label">{{ card.label }}</div>
                <div class="sora-hoi-dap__insight-card-value">{{ card.value }}</div>
                <div v-if="card.note" class="sora-hoi-dap__insight-card-delta">{{ card.note }}</div>
              </div>
            </template>
            <div v-if="excelFile()" class="sora-hoi-dap__insight-card">
              <div class="sora-hoi-dap__insight-card-label">Nguồn dữ liệu</div>
              <sora-file-chip :name="excelFile()!.name" :ext="excelFile()!.ext" :removable="false" />
            </div>
          </template>
        </aside>
      </div>

      <div class="sora-hoi-dap__input-bar">
        <sora-select
          v-if="doneFiles.length > 0"
          v-model="selectedFileId"
          class="sora-hoi-dap__file-context-select"
          aria-label="Chọn file làm ngữ cảnh câu hỏi"
          :options="fileContextOptions"
        />
        <sora-textarea
          v-model="draft"
          class="sora-hoi-dap__input"
          placeholder="Hỏi bất kỳ điều gì, hoặc đính kèm file để hỏi về nội dung..."
          aria-label="Nhập câu hỏi"
          :rows="1"
          @keydown.enter.exact.prevent="submit"
        />
        <sora-button variant="secondary" icon-only aria-label="Đính kèm file" @click="openFilePicker">
          <template #icon>
            <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path
                d="M21.44 11.05 12.25 20.2a5.5 5.5 0 0 1-7.78-7.78l9.19-9.19a3.67 3.67 0 0 1 5.19 5.19l-9.2 9.19a1.83 1.83 0 0 1-2.59-2.59l8.49-8.48"
              />
            </svg>
          </template>
        </sora-button>
        <sora-button icon-only aria-label="Gửi" :disabled="sending" @click="submit">
          <template #icon>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M22 2 11 13" />
              <path d="M22 2 15 22l-4-9-9-4z" />
            </svg>
          </template>
        </sora-button>
      </div>
    </section>
  </div>
</template>

<style scoped lang="scss">
@use '../styles/variables' as v;

.sora-hoi-dap {
  &__sidebar,
  &__main {
    display: flex;
  }
}

.sora-view--hoi-dap {
  display: flex;
  width: 100%;
  height: 100%;
  overflow: hidden;
}

.sora-hoi-dap__main {
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
}

.sora-hoi-dap__header {
  height: 56px;
  flex: 0 0 56px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 v.$space-9;
  border-bottom: 1px solid v.$color-border;
}

.sora-hoi-dap__title {
  font-size: v.$font-size-md;
  font-weight: 600;
}

.sora-hoi-dap__context-usage {
  margin-left: auto;
  margin-right: v.$space-7;
}

.sora-hoi-dap__body {
  position: relative;
  flex: 1;
  display: flex;
  min-height: 0;
}

.sora-hoi-dap__chat {
  flex: 1;
  overflow: auto;
  padding: v.$space-9 v.$space-9;
  display: flex;
  flex-direction: column;
  gap: v.$space-7;
}

.sora-hoi-dap__chat-loading {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.sora-hoi-dap__chat-loading-more {
  display: flex;
  justify-content: center;
  padding: v.$space-3 0;
}

.sora-hoi-dap__chat-error {
  color: v.$color-danger;
  font-size: 13px;
}

.sora-hoi-dap__markdown {
  :deep(p) {
    margin: 0 0 v.$space-2;

    &:last-child {
      margin-bottom: 0;
    }
  }

  :deep(ul),
  :deep(ol) {
    margin: 0 0 v.$space-2;
    padding-left: v.$space-5;
  }

  :deep(h1),
  :deep(h2),
  :deep(h3) {
    margin: v.$space-2 0;
    font-size: 1em;
    font-weight: 700;
  }

  :deep(code) {
    background: v.$color-bg;
    border-radius: v.$radius-sm;
    padding: 0 4px;
  }
}

.sora-hoi-dap__markdown-tabs {
  margin-top: v.$space-3;
}

.sora-hoi-dap__crawled-label {
  margin-top: v.$space-3;
  font-size: 12.5px;
  color: v.$color-text-muted;
}

.sora-hoi-dap__markdown-block {
  margin-top: v.$space-2;
  padding: v.$space-4;
  background: v.$color-bg;
  border: 1px solid v.$color-border;
  border-radius: v.$radius-md;
  overflow-x: auto;

  &--source {
    white-space: pre-wrap;
    font-size: 12.5px;
  }
}

.sora-hoi-dap__insight-toggle {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 11px;
  border: 1px solid v.$color-border;
  border-radius: v.$radius-md;
  background: #fff;
  font-family: inherit;
  font-size: 12.5px;
  font-weight: 600;
  color: v.$color-text-muted;
  cursor: pointer;

  &--active {
    border-color: v.$color-accent;
    background: v.$color-accent-soft;
    color: v.$color-accent;
  }
}

.sora-hoi-dap__file-chip-trigger {
  display: block;
  border: none;
  background: transparent;
  padding: 0;
  cursor: pointer;
  text-align: left;
}

.sora-hoi-dap__insight-link {
  display: block;
  margin-top: v.$space-3;
  border: none;
  background: transparent;
  color: v.$color-accent;
  font-family: inherit;
  font-size: 12px;
  font-weight: 600;
  text-decoration: underline;
  cursor: pointer;
  padding: 0;
}

.sora-hoi-dap__insight {
  position: relative;
  flex: 0 0 auto;
  min-width: 240px;
  max-width: 640px;
  overflow: auto;
  padding: v.$space-7;
  display: flex;
  flex-direction: column;
  gap: v.$space-5;
  border-left: 1px solid v.$color-border;
}

// V-07: handle kéo co giãn width, phủ lên border trái của panel.
.sora-hoi-dap__insight-resize-handle {
  position: absolute;
  top: 0;
  left: -3px;
  width: 6px;
  height: 100%;
  cursor: col-resize;
  z-index: 1;
}

.sora-hoi-dap__insight-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.sora-hoi-dap__insight-title {
  font-size: 12px;
  font-weight: 700;
  color: v.$color-text-muted;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.sora-hoi-dap__insight-close {
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: v.$color-text-muted;
  cursor: pointer;
}

.sora-hoi-dap__insight-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.sora-hoi-dap__insight-auto {
  font-size: 11.5px;
  color: v.$color-text-muted;
}

.sora-hoi-dap__insight-refresh {
  padding: 4px 8px;
  border: 1px solid v.$color-border;
  border-radius: v.$radius-sm;
  background: #fff;
  font-family: inherit;
  font-size: 11px;
  font-weight: 600;
  color: v.$color-text-muted;
  cursor: pointer;
}

.sora-hoi-dap__insight-card {
  background: #fff;
  border: 1px solid v.$color-border;
  border-radius: v.$radius-lg;
  padding: v.$space-6;
}

.sora-hoi-dap__insight-card-label {
  font-size: 12.5px;
  color: v.$color-text-muted;
  margin-bottom: 4px;
}

.sora-hoi-dap__insight-card-value {
  font-size: 22px;
  font-weight: 700;
}

.sora-hoi-dap__insight-card-delta {
  font-size: 12.5px;
  font-weight: 600;
  color: v.$color-accent;
  margin-top: 4px;
}

.sora-hoi-dap__insight-bars {
  display: flex;
  align-items: flex-end;
  gap: v.$space-4;
  height: 70px;
}

.sora-hoi-dap__insight-bar {
  flex: 1;
  background: v.$color-accent-soft;
  border-radius: 4px 4px 0 0;

  &--danger {
    background: v.$color-danger;
  }
}

.sora-hoi-dap__input-bar {
  flex: 0 0 auto;
  display: flex;
  align-items: flex-end;
  gap: v.$space-4;
  padding: v.$space-6 v.$space-9 v.$space-8;
  border-top: 1px solid v.$color-border;
}

.sora-hoi-dap__input {
  flex: 1;
}

</style>
