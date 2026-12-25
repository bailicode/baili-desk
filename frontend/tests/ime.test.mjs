import assert from 'node:assert/strict'
import test from 'node:test'

import {
  installImeInputScrollGuard,
  isImeComposing,
  isPlainEnter,
  normalizeSingleLineText,
  revealInputCaretAtEnd,
  syncAutoGrowTextarea,
} from '../src/utils/ime.js'

test('isImeComposing detects native isComposing and Safari/CJK keyCode 229', () => {
  assert.equal(isImeComposing({ isComposing: true, keyCode: 13 }), true)
  assert.equal(isImeComposing({ isComposing: false, keyCode: 229 }), true)
  assert.equal(isImeComposing({ isComposing: false, keyCode: 13 }), false)
  assert.equal(isImeComposing(null), false)
})

test('isPlainEnter allows bare non-composing Enter and blocks IME or modifier Enter', () => {
  assert.equal(isPlainEnter({ key: 'Enter', isComposing: false, keyCode: 13 }), true)
  assert.equal(isPlainEnter({ key: 'Enter', isComposing: true, keyCode: 13 }), false)
  assert.equal(isPlainEnter({ key: 'Enter', isComposing: false, keyCode: 229 }), false)
  assert.equal(isPlainEnter({ key: 'Enter', shiftKey: true }), false)
  assert.equal(isPlainEnter({ key: 'Enter', ctrlKey: true }), false)
  assert.equal(isPlainEnter({ key: 'Escape' }), false)
})

test('normalizeSingleLineText collapses line breaks into single spaces', () => {
  assert.equal(normalizeSingleLineText('第一行\n第二行\r\n\r\n第三行'), '第一行 第二行 第三行')
  assert.equal(normalizeSingleLineText('  前后空格保留  '), '  前后空格保留  ')
  assert.equal(normalizeSingleLineText(''), '')
  assert.equal(normalizeSingleLineText(null), '')
})

test('revealInputCaretAtEnd only scrolls overflowing text inputs with caret at end', () => {
  const overflowing = {
    tagName: 'INPUT',
    type: 'text',
    value: '注意、家庭网还是公司网？或者还有什么样的环境吗',
    selectionStart: 23,
    selectionEnd: 23,
    scrollWidth: 276,
    clientWidth: 219,
    scrollLeft: 27,
  }
  assert.equal(revealInputCaretAtEnd(overflowing), true)
  assert.equal(overflowing.scrollLeft, 276)

  const middleCaret = { ...overflowing, selectionStart: 10, selectionEnd: 10, scrollLeft: 27 }
  assert.equal(revealInputCaretAtEnd(middleCaret), false)
  assert.equal(middleCaret.scrollLeft, 27)

  const notOverflowing = { ...overflowing, scrollWidth: 200, clientWidth: 219, scrollLeft: 0 }
  assert.equal(revealInputCaretAtEnd(notOverflowing), false)
  assert.equal(notOverflowing.scrollLeft, 0)

  const dateInput = { ...overflowing, type: 'date', scrollLeft: 0 }
  assert.equal(revealInputCaretAtEnd(dateInput), false)
  assert.equal(dateInput.scrollLeft, 0)

  const textarea = { ...overflowing, tagName: 'TEXTAREA', scrollLeft: 0 }
  assert.equal(revealInputCaretAtEnd(textarea), false)
  assert.equal(textarea.scrollLeft, 0)
})

test('installImeInputScrollGuard binds capture compositionend, re-checks on rAF, and cleans up', () => {
  const listeners = new Map()
  const target = {
    addEventListener(type, fn, capture) {
      listeners.set(`${type}:${Boolean(capture)}`, fn)
    },
    removeEventListener(type, fn, capture) {
      const key = `${type}:${Boolean(capture)}`
      if (listeners.get(key) === fn) listeners.delete(key)
    },
  }

  let rafCallback = null
  const el = {
    tagName: 'INPUT',
    type: 'text',
    value: '长文本环境吗',
    selectionStart: 6,
    selectionEnd: 6,
    scrollWidth: 300,
    clientWidth: 200,
    scrollLeft: 40,
    ownerDocument: {
      activeElement: null,
      defaultView: {
        requestAnimationFrame(cb) {
          rafCallback = cb
          return 1
        },
      },
    },
  }
  el.ownerDocument.activeElement = el

  const dispose = installImeInputScrollGuard(target)
  const handler = listeners.get('compositionend:true')
  assert.equal(typeof handler, 'function')

  handler({ target: el })
  assert.equal(el.scrollLeft, 300)

  // 模拟微任务后滚动位置被回退，rAF 复查应再次推到末尾
  el.scrollLeft = 50
  assert.equal(typeof rafCallback, 'function')
  rafCallback()
  assert.equal(el.scrollLeft, 300)

  dispose()
  assert.equal(listeners.size, 0)
})

test('syncAutoGrowTextarea includes border-box borders, clamps maxHeight, and reveals tail line', () => {
  const makeTextarea = ({ scrollHeight, clientHeight, maxHeight, boxSizing = 'border-box', border = '1px' }) => ({
    value: '测试任务',
    selectionStart: 4,
    selectionEnd: 4,
    scrollHeight,
    clientHeight,
    scrollTop: 0,
    style: { height: '', overflowY: '' },
    ownerDocument: {
      defaultView: {
        getComputedStyle() {
          return {
            boxSizing,
            borderTopWidth: border,
            borderBottomWidth: border,
            maxHeight,
          }
        },
      },
    },
  })

  const short = makeTextarea({ scrollHeight: 24, clientHeight: 24, maxHeight: '112px' })
  syncAutoGrowTextarea(short)
  assert.equal(short.style.height, '26px')
  assert.equal(short.style.overflowY, 'hidden')
  assert.equal(short.scrollTop, 0)

  const capped = makeTextarea({ scrollHeight: 168, clientHeight: 110, maxHeight: '112px' })
  syncAutoGrowTextarea(capped)
  assert.equal(capped.style.height, '112px')
  assert.equal(capped.style.overflowY, 'auto')
  assert.equal(capped.scrollTop, 168)
})
