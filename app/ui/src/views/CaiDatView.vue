<script lang="ts" setup>
import { onMounted, ref } from 'vue'
import SoraTabs, { type SoraTabItem } from '../components/sora-tabs/sora-tabs.vue'
import SoraButton from '../components/sora-button/sora-button.vue'
import SoraInput from '../components/sora-input/sora-input.vue'
import SoraSelect, { type SoraSelectOption } from '../components/sora-select/sora-select.vue'
import SoraTextarea from '../components/sora-textarea/sora-textarea.vue'
import { useConnections } from '../composables/useConnections'
import { usePromptSettings } from '../composables/usePromptSettings'
import { useNotificationSettings } from '../composables/useNotificationSettings'
import type { ConnectionTestResult, ModelConnection, RemoteModel } from '../shared/types'

const tabs: SoraTabItem[] = [
  { key: 'model', label: 'Model & Provider' },
  { key: 'prompt', label: 'Prompt & Instruction' },
]
const activeTab = ref('model')

const {
  connections,
  error: connectionsError,
  refresh,
  save,
  remove,
  setDefault,
  testConnection,
  listRemoteModels,
} = useConnections()
onMounted(refresh)

const {
  systemPrompt,
  userPromptDefault,
  saving: savingPrompt,
  error: promptError,
  refresh: refreshPrompt,
  save: savePrompt,
  restoreDefault: restoreDefaultPrompt,
} = usePromptSettings()
onMounted(refreshPrompt)

const { enabled: notificationsEnabled, refresh: refreshNotifications, setEnabled: setNotificationsEnabled } =
  useNotificationSettings()
onMounted(refreshNotifications)

function onToggleNotifications(e: Event) {
  setNotificationsEnabled((e.target as HTMLInputElement).checked)
}

const authHeaderOptions: SoraSelectOption[] = [
  { value: 'bearer', label: 'Authorization: Bearer' },
  { value: 'x-api-key', label: 'x-api-key' },
]

const editingId = ref(0)
const newConnName = ref('')
const newConnBaseUrl = ref('')
const newConnApiKey = ref('')
const newConnAuthHeader = ref('bearer')
const newConnDefaultModelId = ref('')

function handleEditConnection(conn: ModelConnection) {
  editingId.value = conn.id
  newConnName.value = conn.name
  newConnBaseUrl.value = conn.baseUrl
  newConnApiKey.value = conn.apiKey
  newConnAuthHeader.value = conn.authHeader || 'bearer'
  newConnDefaultModelId.value = conn.defaultModelId
  availableModels.value = conn.availableModels ?? []
}

async function handleSaveNewConnection() {
  if (!newConnName.value || !newConnBaseUrl.value) return
  const existing = connections.value.find((c) => c.id === editingId.value)
  const conn: ModelConnection = {
    id: editingId.value,
    name: newConnName.value,
    baseUrl: newConnBaseUrl.value,
    apiKey: newConnApiKey.value,
    defaultModelId: newConnDefaultModelId.value || existing?.defaultModelId || '',
    authHeader: newConnAuthHeader.value,
    isDefault: existing?.isDefault ?? connections.value.length === 0,
    availableModels: availableModels.value.length > 0 ? availableModels.value : existing?.availableModels ?? [],
  }
  await save(conn)
  editingId.value = 0
  newConnName.value = ''
  newConnBaseUrl.value = ''
  newConnApiKey.value = ''
  newConnAuthHeader.value = 'bearer'
  newConnDefaultModelId.value = ''
  availableModels.value = []
}

const loadingModels = ref(false)
const modelsError = ref<string | null>(null)
const availableModels = ref<RemoteModel[]>([])

async function handleLoadModels() {
  loadingModels.value = true
  modelsError.value = null
  availableModels.value = []
  try {
    availableModels.value = await listRemoteModels({
      id: editingId.value,
      name: newConnName.value,
      baseUrl: newConnBaseUrl.value,
      apiKey: newConnApiKey.value,
      defaultModelId: '',
      authHeader: newConnAuthHeader.value,
      isDefault: false,
      availableModels: [],
    })
  } catch (e) {
    modelsError.value = e instanceof Error ? e.message : String(e)
  } finally {
    loadingModels.value = false
  }
}

function handleSelectModel(model: RemoteModel) {
  newConnDefaultModelId.value = model.displayName || model.id
}

const testingConnection = ref(false)
const testResult = ref<ConnectionTestResult | null>(null)

async function handleTestConnection() {
  testingConnection.value = true
  testResult.value = null
  try {
    testResult.value = await testConnection({
      id: editingId.value,
      name: newConnName.value,
      baseUrl: newConnBaseUrl.value,
      apiKey: newConnApiKey.value,
      defaultModelId: '',
      authHeader: newConnAuthHeader.value,
      isDefault: false,
      availableModels: [],
    })
  } catch (e) {
    testResult.value = { ok: false, message: e instanceof Error ? e.message : String(e) }
  } finally {
    testingConnection.value = false
  }
}

async function handleDeleteConnection(id: number) {
  await remove(id)
}

async function handleSetDefault(id: number) {
  await setDefault(id)
}

const promptSaved = ref(false)

async function handleSavePrompt() {
  promptSaved.value = false
  await savePrompt()
  if (!promptError.value) promptSaved.value = true
}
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
        <p v-if="connectionsError" class="sora-cai-dat__error">{{ connectionsError }}</p>
        <p v-else-if="connections.length === 0" class="sora-cai-dat__empty">Chưa có kết nối nào.</p>
        <div
          v-for="conn in connections"
          :key="conn.id"
          class="sora-connection-card"
          :class="{ 'sora-connection-card--default': conn.isDefault }"
        >
          <div class="sora-connection-card__info">
            <div class="sora-connection-card__name-row">
              <span class="sora-connection-card__name">{{ conn.name }}</span>
              <span
                v-if="conn.isDefault"
                class="sora-connection-card__badge sora-connection-card__badge--default"
                >Mặc định</span
              >
            </div>
            <div class="sora-connection-card__endpoint">{{ conn.baseUrl }} · model: {{ conn.defaultModelId }}</div>
          </div>
          <div class="sora-connection-card__actions">
            <SoraButton v-if="!conn.isDefault" variant="secondary" @click="handleSetDefault(conn.id)"
              >Đặt mặc định</SoraButton
            >
            <SoraButton variant="secondary" @click="handleEditConnection(conn)">Sửa</SoraButton>
            <SoraButton
              variant="danger"
              icon-only
              aria-label="Xoá kết nối"
              @click="handleDeleteConnection(conn.id)"
            >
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
          <div class="sora-cai-dat__form-actions-left">
            <SoraButton variant="secondary" :disabled="testingConnection" @click="handleTestConnection">
              {{ testingConnection ? 'Đang kiểm tra...' : 'Kiểm tra kết nối' }}
            </SoraButton>
            <SoraButton variant="secondary" :disabled="loadingModels" @click="handleLoadModels">
              {{ loadingModels ? 'Đang tải...' : 'Tải danh sách model' }}
            </SoraButton>
          </div>
          <SoraButton variant="primary" @click="handleSaveNewConnection">Lưu kết nối</SoraButton>
        </div>
        <p
          v-if="testResult"
          class="sora-cai-dat__test-result"
          :class="{ 'sora-cai-dat__test-result--error': !testResult.ok }"
        >
          {{ testResult.message }}
        </p>
        <p v-if="modelsError" class="sora-cai-dat__test-result sora-cai-dat__test-result--error">
          {{ modelsError }}
        </p>
        <p v-if="newConnDefaultModelId" class="sora-cai-dat__model-selected">
          Model mặc định: <strong>{{ newConnDefaultModelId }}</strong>
        </p>

        <table v-if="availableModels.length > 0" class="sora-model-table">
          <thead>
            <tr>
              <th>Mã model</th>
              <th>Tên hiển thị</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="model in availableModels" :key="model.id">
              <td class="sora-model-table__id">{{ model.id }}</td>
              <td><SoraInput v-model="model.displayName" /></td>
              <td>
                <SoraButton variant="secondary" @click="handleSelectModel(model)">Chọn</SoraButton>
              </td>
            </tr>
          </tbody>
        </table>
      </section>
    </div>

    <div v-else class="sora-cai-dat__panel">
      <section class="sora-cai-dat__form">
        <div class="sora-cai-dat__form-title-row">
          <div class="sora-cai-dat__form-title">System prompt</div>
          <SoraButton variant="ghost" @click="restoreDefaultPrompt">Khôi phục mặc định</SoraButton>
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

      <p v-if="promptError" class="sora-cai-dat__error">{{ promptError }}</p>
      <p v-else-if="promptSaved" class="sora-cai-dat__test-result">Đã lưu.</p>

      <div class="sora-cai-dat__form-actions sora-cai-dat__form-actions--end">
        <SoraButton variant="primary" :disabled="savingPrompt" @click="handleSavePrompt">
          {{ savingPrompt ? 'Đang lưu...' : 'Lưu thay đổi' }}
        </SoraButton>
      </div>

      <section class="sora-cai-dat__form">
        <label class="sora-cai-dat__toggle">
          <input
            type="checkbox"
            class="sora-cai-dat__toggle-input"
            :checked="notificationsEnabled"
            @change="onToggleNotifications"
          />
          Thông báo khi có câu trả lời mới
        </label>
      </section>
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
  min-height: 0;
  overflow-y: auto;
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

  &__error {
    margin: 0;
    color: v.$color-warning;
    font-size: v.$font-size-sm;
  }

  &__empty {
    margin: 0;
    color: v.$color-text-muted;
    font-size: v.$font-size-sm;
  }

  &__test-result {
    margin: 0;
    color: v.$color-accent;
    font-size: v.$font-size-sm;

    &--error {
      color: v.$color-warning;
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

      &-left {
        display: flex;
        gap: v.$space-3;
      }
    }
  }

  &__model-selected {
    margin: 0;
    font-size: v.$font-size-sm;
    color: v.$color-text-muted;
  }
}

.sora-model-table {
  width: 100%;
  border-collapse: collapse;

  th {
    text-align: left;
    font-size: 12px;
    font-weight: 700;
    color: v.$color-text-muted;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    padding: 6px 8px;
  }

  td {
    padding: 6px 8px;
    border-top: 1px solid v.$color-border;
  }

  &__id {
    font-family: monospace;
    font-size: v.$font-size-sm;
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

  &__toggle {
    display: flex;
    align-items: center;
    gap: v.$space-2;
    cursor: pointer;
  }
}
</style>
