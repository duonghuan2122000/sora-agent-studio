import { defineComponent, h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createWebHashHistory } from 'vue-router'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useFocusConversation } from './useFocusConversation'
import { useConversationHistory, resetConversationHistory } from './useConversationHistory'
import { FOCUS_CONVERSATION } from '../shared/events'

const { listeners } = vi.hoisted(() => ({
  listeners: {} as Record<string, ((...args: unknown[]) => void)[]>,
}))
vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn((event: string, cb: (...args: unknown[]) => void) => {
      listeners[event] = listeners[event] ?? []
      listeners[event].push(cb)
      return () => {
        listeners[event] = (listeners[event] ?? []).filter((f) => f !== cb)
      }
    }),
  },
}))
vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  ListConversations: vi.fn(async () => []),
}))

function emit(event: string, data: unknown) {
  for (const cb of listeners[event] ?? []) cb({ data })
}

function createTestRouter() {
  return createRouter({
    history: createWebHashHistory(),
    routes: [
      { path: '/hoi-dap', name: 'hoi-dap', component: { template: '<div/>' } },
      { path: '/cai-dat', name: 'cai-dat', component: { template: '<div/>' } },
    ],
  })
}

const TestHost = defineComponent({
  setup() {
    useFocusConversation()
    return () => h('div')
  },
})

beforeEach(() => {
  resetConversationHistory()
  for (const k of Object.keys(listeners)) delete listeners[k]
})

describe('useFocusConversation', () => {
  it('nhận FOCUS_CONVERSATION → openFromHistory đúng id + chuyển sang /hoi-dap khi đang ở màn khác', async () => {
    const router = createTestRouter()
    router.push('/cai-dat')
    await router.isReady()

    mount(TestHost, { global: { plugins: [router] } })

    const { pendingConversationId, pendingNonce } = useConversationHistory()
    const nonceBefore = pendingNonce.value

    emit(FOCUS_CONVERSATION, { conversationId: 7 })
    await flushPromises()

    expect(pendingConversationId.value).toBe(7)
    expect(pendingNonce.value).toBe(nonceBefore + 1)
    expect(router.currentRoute.value.path).toBe('/hoi-dap')
  })

  it('không điều hướng khi đã ở /hoi-dap', async () => {
    const router = createTestRouter()
    router.push('/hoi-dap')
    await router.isReady()

    mount(TestHost, { global: { plugins: [router] } })

    emit(FOCUS_CONVERSATION, { conversationId: 9 })

    expect(router.currentRoute.value.path).toBe('/hoi-dap')
  })
})
