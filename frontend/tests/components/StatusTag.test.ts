import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import StatusTag from '@/components/StatusTag.vue'

describe('StatusTag', () => {
  it('renders correctly with draft status', () => {
    const wrapper = mount(StatusTag, {
      props: { status: 'draft' }
    })
    expect(wrapper.text()).toContain('草稿')
  })

  it('renders correctly with completed status', () => {
    const wrapper = mount(StatusTag, {
      props: { status: 'completed' }
    })
    expect(wrapper.text()).toContain('已完成')
  })

  it('renders correctly with unknown status', () => {
    const wrapper = mount(StatusTag, {
      props: { status: 'unknown' }
    })
    expect(wrapper.text()).toContain('unknown')
  })
})