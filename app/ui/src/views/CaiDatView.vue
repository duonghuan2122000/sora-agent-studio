<script lang="ts" setup>
import { ref } from 'vue'
import SoraTabs, { type SoraTabItem } from '../components/sora-tabs/sora-tabs.vue'
import SoraButton from '../components/sora-button/sora-button.vue'
import SoraInput from '../components/sora-input/sora-input.vue'
import SoraSelect, { type SoraSelectOption } from '../components/sora-select/sora-select.vue'
import SoraTextarea from '../components/sora-textarea/sora-textarea.vue'

const tabs: SoraTabItem[] = [
  { key: 'model', label: 'Model & Provider' },
  { key: 'prompt', label: 'Prompt & Instruction' },
]
const activeTab = ref('model')

// Mock — S-03 sẽ thay bằng dữ liệu thật qua IPC
interface MockConnection {
  id: string
  name: string
  baseUrl: string
  model: string
  isDefault: boolean
  status?: 'default' | 'error'
  statusLabel?: string
}

const connections = ref<MockConnection[]>([
  {
    id: 'c1',
    name: 'Claude (qua proxy nội bộ)',
    baseUrl: 'https://api.anthropic.com/v1',
    model: 'claude-sonnet-5',
    isDefault: true,
    status: 'default',
    statusLabel: 'Mặc định',
  },
  {
    id: 'c2',
    name: 'GPT-4o mini',
    baseUrl: 'https://api.openai.com/v1',
    model: 'gpt-4o-mini',
    isDefault: false,
  },
  {
    id: 'c3',
    name: 'Llama 3 (local)',
    baseUrl: 'http://localhost:11434/v1',
    model: 'llama3',
    isDefault: false,
    status: 'error',
    statusLabel: 'Chưa kết nối được',
  },
])

const authHeaderOptions: SoraSelectOption[] = [
  { value: 'bearer', label: 'Authorization: Bearer' },
  { value: 'x-api-key', label: 'x-api-key' },
]

const newConnName = ref('')
const newConnBaseUrl = ref('')
const newConnApiKey = ref('')
const newConnAuthHeader = ref('bearer')

const systemPrompt = ref(
  'Bạn là Sora Agent — trợ lý văn phòng nội bộ. Luôn trả lời bằng tiếng Việt, ngắn gọn, có trích dẫn nguồn file khi dùng dữ liệu đính kèm. Không tự suy diễn số liệu khi không có trong tài liệu nguồn. Nếu không chắc chắn, hãy nói rõ là không chắc chắn thay vì đoán.',
)
const userPromptDefault = ref('')
</script>

<template>
  <div class="sora-view sora-view--cai-dat">
    <div class="sora-view__header">
      <h1 class="sora-view__title">Cài đặt</h1>
      <p class="sora-view__subtitle">
        Quản lý kết nối model/provider và tuỳ chỉnh prompt mặc định của agent.
      </p>
    </div>

    <SoraTabs :items="tabs" :active-key="activeTab" @update:active-key="activeTab = $event" />

    <div v-if="activeTab === 'model'" class="sora-cai-dat__panel">
      <section class="sora-cai-dat__section">
        <div class="sora-cai-dat__section-label">Kết nối đã lưu</div>
        <div
          v-for="conn in connections"
          :key="conn.id"
          class="sora-connection-card"
          :class="{ 'sora-connection-card--default': conn.status === 'default' }"
        >
          <div class="sora-connection-card__info">
            <div class="sora-connection-card__name-row">
              <span class="sora-connection-card__name">{{ conn.name }}</span>
              <span
                v-if="conn.statusLabel"
                class="sora-connection-card__badge"
                :class="`sora-connection-card__badge--${conn.status}`"
                >{{ conn.statusLabel }}</span
              >
            </div>
            <div class="sora-connection-card__endpoint">{{ conn.baseUrl }} · model: {{ conn.model }}</div>
          </div>
          <div class="sora-connection-card__actions">
            <SoraButton v-if="!conn.isDefault" variant="secondary">Đặt mặc định</SoraButton>
            <SoraButton variant="secondary">Sửa</SoraButton>
            <SoraButton variant="danger" icon-only aria-label="Xoá kết nối">
              <template #icon>
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2m3 0-1 14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2L4 6" />
                </svg>
              </template>
            </SoraButton>
          </div>
        </div>
      </section>

      <section class="sora-cai-dat__form">
        <div class="sora-cai-dat__form-title">Thêm kết nối mới</div>

        <SoraInput
          v-model="newConnName"
          label="Tên kết nối"
          placeholder="VD: Claude production, OpenAI backup..."
        />
        <SoraInput
          v-model="newConnBaseUrl"
          label="Base URL"
          placeholder="https://api.openai.com/v1"
        />
        <div class="sora-cai-dat__form-row">
          <SoraInput v-model="newConnApiKey" label="API Key" type="password" placeholder="sk-••••••••••••••••" />
          <SoraSelect v-model="newConnAuthHeader" label="Header xác thực" :options="authHeaderOptions" />
        </div>

        <div class="sora-cai-dat__form-actions">
          <SoraButton variant="secondary">Kiểm tra kết nối</SoraButton>
          <SoraButton variant="primary">Lưu kết nối</SoraButton>
        </div>
      </section>
    </div>

    <div v-else class="sora-cai-dat__panel">
      <section class="sora-cai-dat__form">
        <div class="sora-cai-dat__form-title-row">
          <div class="sora-cai-dat__form-title">System prompt</div>
          <SoraButton variant="ghost">Khôi phục mặc định</SoraButton>
        </div>
        <SoraTextarea v-model="systemPrompt" :rows="7" />
      </section>

      <section class="sora-cai-dat__form">
        <div class="sora-cai-dat__form-title">User prompt mặc định</div>
        <SoraTextarea
          v-model="userPromptDefault"
          :rows="3"
          placeholder="VD: Tóm tắt nội dung chính của file vừa đính kèm giúp tôi"
        />
      </section>

      <div class="sora-cai-dat__form-actions sora-cai-dat__form-actions--end">
        <SoraButton variant="primary">Lưu thay đổi</SoraButton>
      </div>
    </div>
  </div>
</template>

<style lang="scss">
@use '../styles/variables' as v;

.sora-view--cai-dat {
  display: flex;
  flex-direction: column;
  gap: v.$space-9;
  padding: 36px 44px;
  max-width: 900px;
}

.sora-view__title {
  margin: 0 0 v.$space-1;
  font-size: 22px;
}

.sora-view__subtitle {
  margin: 0;
  color: v.$color-text-muted;
  font-size: v.$font-size-sm;
  max-width: 560px;
}

.sora-cai-dat {
  &__panel {
    display: flex;
    flex-direction: column;
    gap: v.$space-9;
  }

  &__section {
    display: flex;
    flex-direction: column;
    gap: v.$space-5;

    &-label {
      font-size: 12px;
      font-weight: 700;
      color: v.$color-text-muted;
      text-transform: uppercase;
      letter-spacing: 0.04em;
    }
  }

  &__form {
    background: v.$color-surface;
    border: 1px solid v.$color-border;
    border-radius: v.$radius-lg;
    padding: v.$space-9;
    display: flex;
    flex-direction: column;
    gap: v.$space-7;

    &-title {
      font-size: v.$font-size-base;
      font-weight: 700;
    }

    &-title-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
    }

    &-row {
      display: grid;
      grid-template-columns: 2fr 1fr;
      gap: v.$space-7;
    }

    &-actions {
      display: flex;
      justify-content: space-between;
      align-items: center;

      &--end {
        justify-content: flex-end;
      }
    }
  }
}

.sora-connection-card {
  background: v.$color-surface;
  border: 1px solid v.$color-border;
  border-radius: v.$radius-lg;
  padding: v.$space-7 18px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: v.$space-5;

  &--default {
    border: 1.5px solid v.$color-accent;
  }

  &__name-row {
    display: flex;
    align-items: center;
    gap: v.$space-3;
    margin-bottom: 3px;
  }

  &__name {
    font-size: v.$font-size-base;
    font-weight: 700;
  }

  &__badge {
    font-size: 11px;
    font-weight: 700;
    padding: 2px 9px;
    border-radius: v.$radius-pill;

    &--default {
      background: v.$color-accent-soft;
      color: v.$color-accent;
    }

    &--error {
      background: v.$color-warning-soft;
      color: v.$color-warning;
    }
  }

  &__endpoint {
    font-size: v.$font-size-sm;
    color: v.$color-text-muted;
    font-family: monospace;
  }

  &__actions {
    display: flex;
    gap: v.$space-3;
    flex: 0 0 auto;
  }
}
</style>
