import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ProcessingSteps from './ProcessingSteps.vue'

const stepsDone = [
  { label: 'Đọc file', status: 'done' as const },
  { label: 'Trích xuất bảng', status: 'done' as const },
]

const stepsDoing = [
  { label: 'Đọc dữ liệu', status: 'done' as const },
  { label: 'Đối chiếu số liệu', status: 'doing' as const },
  { label: 'Soạn câu trả lời', status: 'pending' as const },
]

describe('ProcessingSteps', () => {
  it('shows "Đã xử lý qua N bước" with check icon when all steps done', () => {
    const wrapper = mount(ProcessingSteps, { props: { steps: stepsDone } })
    expect(wrapper.text()).toContain('Đã xử lý qua 2 bước')
    expect(wrapper.find('[data-testid="icon-doing"]').exists()).toBe(false)
  })

  it('shows "Đang xử lý…" with spinner icon when a step is doing', () => {
    const wrapper = mount(ProcessingSteps, { props: { steps: stepsDoing } })
    expect(wrapper.text()).toContain('Đang xử lý…')
  })

  it('renders done/doing/pending icons correctly for each step', () => {
    const wrapper = mount(ProcessingSteps, { props: { steps: stepsDoing } })
    const items = wrapper.findAll('.processing-steps__step')
    expect(items[0].find('.processing-steps__step-icon--done').exists()).toBe(true)
    expect(items[1].find('.processing-steps__step-icon--doing').exists()).toBe(true)
    expect(items[2].find('.processing-steps__step-icon--pending').exists()).toBe(true)
  })

  it('toggles the step list when the header is clicked', async () => {
    const wrapper = mount(ProcessingSteps, { props: { steps: stepsDone } })
    expect(wrapper.find('.processing-steps__list').exists()).toBe(true)
    await wrapper.find('.processing-steps__header').trigger('click')
    expect(wrapper.find('.processing-steps__list').exists()).toBe(false)
    await wrapper.find('.processing-steps__header').trigger('click')
    expect(wrapper.find('.processing-steps__list').exists()).toBe(true)
  })

  it('renders nothing when steps list is empty', () => {
    const wrapper = mount(ProcessingSteps, { props: { steps: [] } })
    expect(wrapper.find('.processing-steps').exists()).toBe(false)
  })
})
