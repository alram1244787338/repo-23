import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import PriorityTag from '@/components/PriorityTag.vue'

describe('PriorityTag', () => {
  it('renders correctly with high priority', () => {
    const wrapper = mount(PriorityTag, {
      props: { priority: 'high' }
    })
    expect(wrapper.text()).toContain('高')
  })

  it('renders correctly with medium priority', () => {
    const wrapper = mount(PriorityTag, {
      props: { priority: 'medium' }
    })
    expect(wrapper.text()).toContain('中')
  })

  it('renders correctly with low priority', () => {
    const wrapper = mount(PriorityTag, {
      props: { priority: 'low' }
    })
    expect(wrapper.text()).toContain('低')
  })
})