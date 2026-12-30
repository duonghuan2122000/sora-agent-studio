<script lang="ts" setup>
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import SoraButton from './sora-button/sora-button.vue'
import SoraAvatar from './sora-avatar/sora-avatar.vue'
import SoraUpdateBanner from './sora-update-banner/sora-update-banner.vue'
import SoraFileChip from './sora-file-chip/sora-file-chip.vue'
import { useConversationHistory } from '../composables/useConversationHistory'
import { useAppUpdate } from '../composables/useAppUpdate'
import { useSessionFiles } from '../composables/useSessionFiles'
import { useFocusConversation } from '../composables/useFocusConversation'

// R-15: "Lịch sử hội thoại" gom lên cấp menu chính (AppShell), không còn riêng của HoiDapView —
// luôn thấy/truy cập được dù đang ở màn nào (ví dụ Cài đặt).
const router = useRouter()
const { historyItems, activeConversationId, loadHistory, openFromHistory, requestNewSession } =
  useConversationHistory()
// G-01: "File trong phiên này" gộp vào sidebar chung (không còn cột riêng ở HoiDapView),
// chỉ hiện khi đang ở màn Hỏi đáp.
const { files: sessionFiles } = useSessionFiles()
const isHoiDap = computed(() => router.currentRoute.value.path === '/hoi-dap')
// U-07: kiểm tra cập nhật khi mở app, hiện banner ở cấp khung ứng dụng (thấy dù đang ở màn nào).
const { updateInfo, dismissed, checkForUpdate, dismiss } = useAppUpdate()
// T-06: click OS notification (T-05) → mở đúng hội thoại + chuyển sang Hỏi đáp.
useFocusConversation()
onMounted(() => {
  loadHistory()
  checkForUpdate()
})

function openHistoryItem(id: number) {
  openFromHistory(id)
  if (router.currentRoute.value.path !== '/hoi-dap') router.push('/hoi-dap')
}

function onNewSession() {
  requestNewSession()
  if (router.currentRoute.value.path !== '/hoi-dap') router.push('/hoi-dap')
}
</script>

<template>
  <div class="sora-app-shell">
    <aside class="sora-app-shell__sidebar">
      <div class="sora-app-shell__brand">
        <div class="sora-app-shell__logo">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="2">
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v3M12 19v3M4.2 4.2l2.2 2.2M17.6 17.6l2.2 2.2M2 12h3M19 12h3M4.2 19.8l2.2-2.2M17.6 6.4l2.2-2.2" />
          </svg>
        </div>
        <span class="sora-app-shell__brand-name">Sora Agent</span>
      </div>

      <nav class="sora-app-shell__nav">
        <router-link to="/hoi-dap" class="sora-app-shell__nav-item">
          <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
          </svg>
          Hỏi đáp
        </router-link>
        <router-link to="/cai-dat" class="sora-app-shell__nav-item">
          <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="3" />
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.6 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.6a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
          </svg>
          Cài đặt
        </router-link>
      </nav>

      <sora-button class="sora-app-shell__new-session" @click="onNewSession">
        <template #icon>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M12 5v14M5 12h14" />
          </svg>
        </template>
        Phiên hỏi đáp mới
      </sora-button>

      <template v-if="isHoiDap">
        <div class="sora-app-shell__section-label">Lịch sử hội thoại</div>
        <div class="sora-app-shell__history">
          <button
            v-for="item in historyItems"
            :key="item.id"
            type="button"
            class="sora-app-shell__history-item"
            :class="{ 'sora-app-shell__history-item--active': item.id === activeConversationId }"
            @click="openHistoryItem(item.id)"
          >
            {{ item.title }}
          </button>
        </div>
      </template>

      <template v-if="isHoiDap && sessionFiles.length">
        <div class="sora-app-shell__section-label">File trong phiên này</div>
        <div class="sora-app-shell__files">
          <sora-file-chip
            v-for="f in sessionFiles"
            :key="f.id"
            :name="f.name"
            :ext="f.ext"
            :status="f.status"
            :removable="false"
          />
        </div>
      </template>

      <div class="sora-app-shell__user">
        <sora-avatar initials="DH" />
        <span class="sora-app-shell__user-name">Dương Huấn</span>
      </div>
    </aside>

    <main class="sora-app-shell__content">
      <sora-update-banner
        v-if="updateInfo && !dismissed"
        :version="updateInfo.version"
        :download-url="updateInfo.downloadUrl"
        @close="dismiss"
      />
      <router-view />
    </main>
  </div>
</template>

<style lang="scss">
@use '../styles/variables' as v;

.sora-app-shell {
  display: flex;
  width: 100%;
  height: 100vh;
  overflow: hidden;

  &__sidebar {
    width: 260px;
    min-width: 220px;
    flex: 0 0 260px;
    background: v.$color-surface;
    border-right: 1px solid v.$color-border;
    display: flex;
    flex-direction: column;
    min-height: 0;
    padding: v.$space-8 v.$space-7;
  }

  &__brand {
    display: flex;
    align-items: center;
    gap: v.$space-4;
    padding: 0 v.$space-1 v.$space-8 v.$space-1;
  }

  &__logo {
    width: 28px;
    height: 28px;
    border-radius: v.$radius-md;
    background: v.$color-accent;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  &__brand-name {
    font-weight: 700;
    font-size: v.$font-size-md;
  }

  &__nav {
    display: flex;
    flex-direction: column;
    margin-bottom: v.$space-8;
  }

  &__nav-item {
    display: flex;
    align-items: center;
    gap: v.$space-4;
    padding: 9px v.$space-5;
    border-radius: v.$radius-md;
    color: v.$color-text-muted;
    font-size: v.$font-size-base;
    font-weight: 500;
    margin-bottom: v.$space-1;
    text-decoration: none;

    &.router-link-active {
      background: v.$color-accent-soft;
      color: v.$color-accent;
      font-weight: 600;
    }
  }

  &__new-session {
    width: 100%;
    margin-bottom: v.$space-8;
  }

  &__section-label {
    font-size: 11px;
    font-weight: 600;
    color: v.$color-text-muted;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    padding: 0 v.$space-1;
    margin-bottom: v.$space-3;
  }

  &__history {
    display: flex;
    flex-direction: column;
    gap: 2px;
    overflow: auto;
    flex: 1;
    min-height: 0;
  }

  &__files {
    display: flex;
    flex-direction: column;
    gap: v.$space-1;
    margin-bottom: v.$space-8;
  }

  &__history-item {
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

  &__user {
    display: flex;
    align-items: center;
    gap: v.$space-4;
    padding: v.$space-4 v.$space-1;
    border-top: 1px solid v.$color-border;
    margin-top: v.$space-4;
    flex: 0 0 auto;
  }

  &__user-name {
    font-size: 13px;
    font-weight: 600;
  }

  &__content {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
}
</style>
