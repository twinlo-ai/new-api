import { describe, expect, it } from 'vitest'
import {
  twinloModelFilterText,
  twinloModelFilterValue,
} from '../twinlo-model-filter'

const models = ['doubao-seedance-2-0-260128', 'doubao-seedance-2-0-fast-260128']

describe('twinlo model filter', () => {
  it('matches a listed model exactly', () => {
    expect(twinloModelFilterValue('doubao-seedance-2-0-260128', models)).toBe(
      'doubao-seedance-2-0-260128'
    )
  })

  it('matches typed text as part of a name', () => {
    expect(twinloModelFilterValue(' fast ', models)).toBe('%fast%')
    expect(twinloModelFilterText('%fast%')).toBe('fast')
  })

  it('keeps text the user wrote with % and empty text as they are', () => {
    expect(twinloModelFilterValue('doubao%fast', models)).toBe('doubao%fast')
    expect(twinloModelFilterText('doubao%fast')).toBe('doubao%fast')
    expect(twinloModelFilterValue('', models)).toBe('')
    expect(twinloModelFilterText(undefined)).toBe('')
  })
})
