<script lang="ts" setup>
// Dữ liệu mock cứng — M-01 chỉ dựng khung tĩnh, chưa nối BE (xem M-07/M-08)
import SoraButton from '../components/sora-button/sora-button.vue'
import SoraSelect from '../components/sora-select/sora-select.vue'
import SoraTextarea from '../components/sora-textarea/sora-textarea.vue'
import SoraChatBubble from '../components/sora-chat-bubble/sora-chat-bubble.vue'
import SoraFileChip from '../components/sora-file-chip/sora-file-chip.vue'
import SoraAvatar from '../components/sora-avatar/sora-avatar.vue'
import ContextUsageBadge from '../components/ContextUsageBadge.vue'

const contextUsage = { used: 24500, total: 100000 }

const sessionFiles = [{ name: 'bao-cao-q4.xlsx', ext: 'XLS', sizeLabel: '' }]

const historyItems = [
  { id: 1, title: 'Tóm tắt báo cáo Q4', active: true },
  { id: 2, title: 'So sánh 2 bảng Excel chi phí', active: false },
  { id: 3, title: 'Hỏi về quy trình nghỉ phép', active: false },
  { id: 4, title: 'Convert hợp đồng sang .md', active: false },
]

const modelOptions = [
  { value: 'claude-sonnet', label: 'Claude Sonnet' },
  { value: 'gpt-4o-mini', label: 'GPT-4o mini' },
  { value: 'llama-3-local', label: 'Llama 3 (local)' },
]

const messages = [
  { id: 1, role: 'user' as const, text: 'Tóm tắt doanh thu và chi phí quý 4 giúp tôi, so với quý 3 tăng hay giảm?' },
  {
    id: 2,
    role: 'assistant' as const,
    text: 'Doanh thu Q4 đạt 4.82 tỷ, tăng +12.4% so với Q3 (4.29 tỷ). Chi phí vận hành tăng nhẹ +3.1%. Biên lợi nhuận gộp cải thiện từ 31% lên 35%.',
  },
]
</script>

<template>
  <div class="sora-view sora-view--hoi-dap">
    <aside class="sora-hoi-dap__sidebar">
      <sora-button class="sora-hoi-dap__new-session">
        <template #icon>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M12 5v14M5 12h14" />
          </svg>
        </template>
        Phiên hỏi đáp mới
      </sora-button>

      <div class="sora-hoi-dap__section-label">File trong phiên này</div>
      <div class="sora-hoi-dap__files">
        <sora-file-chip
          v-for="f in sessionFiles"
          :key="f.name"
          :name="f.name"
          :ext="f.ext"
          :removable="false"
        />
      </div>

      <div class="sora-hoi-dap__section-label">Lịch sử hội thoại</div>
      <div class="sora-hoi-dap__history">
        <button
          v-for="item in historyItems"
          :key="item.id"
          type="button"
          class="sora-hoi-dap__history-item"
          :class="{ 'sora-hoi-dap__history-item--active': item.active }"
        >
          {{ item.title }}
        </button>
      </div>

      <div class="sora-hoi-dap__user">
        <sora-avatar initials="DH" />
        <span class="sora-hoi-dap__user-name">Dương Huấn</span>
      </div>
    </aside>

    <section class="sora-hoi-dap__main">
      <header class="sora-hoi-dap__header">
        <div class="sora-hoi-dap__title">Tóm tắt báo cáo Q4</div>
        <context-usage-badge class="sora-hoi-dap__context-usage" :used="contextUsage.used" :total="contextUsage.total" />
        <sora-select
          class="sora-hoi-dap__model-select"
          aria-label="Chọn model AI"
          model-value="claude-sonnet"
          :options="modelOptions"
        />
      </header>

      <div class="sora-hoi-dap__chat">
        <sora-chat-bubble v-for="m in messages" :key="m.id" :role="m.role">
          {{ m.text }}
        </sora-chat-bubble>
      </div>

      <div class="sora-hoi-dap__input-bar">
        <sora-textarea
          class="sora-hoi-dap__input"
          placeholder="Hỏi bất kỳ điều gì, hoặc đính kèm file để hỏi về nội dung..."
          aria-label="Nhập câu hỏi"
          :rows="1"
        />
        <sora-button variant="secondary" icon-only aria-label="Đính kèm file">
          <template #icon>
            <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path
                d="M21.44 11.05 12.25 20.2a5.5 5.5 0 0 1-7.78-7.78l9.19-9.19a3.67 3.67 0 0 1 5.19 5.19l-9.2 9.19a1.83 1.83 0 0 1-2.59-2.59l8.49-8.48"
              />
            </svg>
          </template>
        </sora-button>
        <sora-button icon-only aria-label="Gửi">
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
  min-height: 100%;
}

.sora-hoi-dap__sidebar {
  width: 240px;
  min-width: 200px;
  flex: 0 0 240px;
  flex-direction: column;
  padding: v.$space-7 v.$space-5;
  border-right: 1px solid v.$color-border;
}

.sora-hoi-dap__new-session {
  width: 100%;
  margin-bottom: v.$space-8;
}

.sora-hoi-dap__section-label {
  font-size: 11px;
  font-weight: 600;
  color: v.$color-text-muted;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  padding: 0 v.$space-1;
  margin-bottom: v.$space-3;
}

.sora-hoi-dap__files {
  display: flex;
  flex-direction: column;
  gap: v.$space-1;
  margin-bottom: v.$space-8;
}

.sora-hoi-dap__history {
  display: flex;
  flex-direction: column;
  gap: 2px;
  overflow: auto;
  flex: 1;
}

.sora-hoi-dap__history-item {
  display: block;
  width: 100%;
  text-align: left;
  padding: 9px v.$space-4;
  border: none;
  background: transparent;
  border-radius: v.$radius-md;
  font-size: 13.5px;
  color: v.$color-text-muted;
  cursor: pointer;

  &--active {
    background: v.$color-accent-soft;
    color: v.$color-text;
    font-weight: 600;
  }
}

.sora-hoi-dap__user {
  display: flex;
  align-items: center;
  gap: v.$space-4;
  padding: v.$space-4 v.$space-1;
  border-top: 1px solid v.$color-border;
  margin-top: v.$space-4;
}

.sora-hoi-dap__user-name {
  font-size: 13px;
  font-weight: 600;
}

.sora-hoi-dap__main {
  flex: 1;
  flex-direction: column;
  min-width: 0;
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

.sora-hoi-dap__chat {
  flex: 1;
  overflow: auto;
  padding: v.$space-9 v.$space-9;
  display: flex;
  flex-direction: column;
  gap: v.$space-7;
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
