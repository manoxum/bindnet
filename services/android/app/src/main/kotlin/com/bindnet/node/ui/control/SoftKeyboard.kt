package com.bindnet.node.ui.control

import android.annotation.SuppressLint
import android.content.Context
import android.text.InputType
import android.view.KeyCharacterMap
import android.view.KeyEvent
import android.view.View
import android.view.inputmethod.BaseInputConnection
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputConnection
import android.view.inputmethod.InputMethodManager
import com.bindnet.node.core.control.input.Keys
import com.bindnet.node.core.control.input.RemoteKeyboard
import com.bindnet.node.vpn.Connection

/**
 * Recebe o que se escreve no teclado do Android e passa-o logo ao computador: não há
 * caixa de texto deste lado. Pede um campo sem sugestões, para cada letra seguir sozinha.
 */
@SuppressLint("ViewConstructor") // só se cria a partir do Compose
class SoftKeyboard(context: Context, private val type: (RemoteKeyboard.() -> Unit) -> Unit) : View(context) {
    init {
        isFocusable = true
        isFocusableInTouchMode = true
    }

    private val manager = context.getSystemService(InputMethodManager::class.java)

    fun open() {
        requestFocus()
        manager.showSoftInput(this, 0)
    }

    fun close() {
        manager.hideSoftInputFromWindow(windowToken, 0)
    }

    override fun onCheckIsTextEditor() = true

    override fun onCreateInputConnection(info: EditorInfo): InputConnection {
        info.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD or InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
        info.imeOptions = EditorInfo.IME_FLAG_NO_FULLSCREEN or EditorInfo.IME_FLAG_NO_EXTRACT_UI or EditorInfo.IME_ACTION_NONE
        type { finishComposing() }
        return Connection()
    }

    /** Teclado físico ligado ao celular, e os teclados do Android que enviam teclas. */
    override fun onKeyDown(code: Int, event: KeyEvent): Boolean {
        val key = codes[code]
        val character = event.unicodeChar and KeyCharacterMap.COMBINING_ACCENT_MASK
        when {
            key != null -> type { tap(key) }
            character != 0 && !event.isCtrlPressed && !event.isAltPressed -> type { commit(String(Character.toChars(character))) }
            else -> return super.onKeyDown(code, event)
        }
        return true
    }

    private inner class Connection : BaseInputConnection(this, false) {
        override fun commitText(text: CharSequence, cursor: Int): Boolean {
            type { commit(text.toString()) }
            return true
        }

        override fun setComposingText(text: CharSequence, cursor: Int): Boolean {
            type { compose(text.toString()) }
            return true
        }

        override fun finishComposingText(): Boolean {
            type { finishComposing() }
            return true
        }

        override fun deleteSurroundingText(before: Int, after: Int): Boolean {
            type {
                repeat(before) { tap(Keys.BACKSPACE) }
                repeat(after) { tap(Keys.DELETE) }
            }
            return true
        }

        override fun performEditorAction(action: Int): Boolean {
            type { tap(Keys.ENTER) }
            return true
        }
    }

    private companion object {
        val codes = mapOf(
            KeyEvent.KEYCODE_ENTER to Keys.ENTER, KeyEvent.KEYCODE_NUMPAD_ENTER to Keys.ENTER,
            KeyEvent.KEYCODE_DEL to Keys.BACKSPACE, KeyEvent.KEYCODE_FORWARD_DEL to Keys.DELETE,
            KeyEvent.KEYCODE_TAB to Keys.TAB, KeyEvent.KEYCODE_ESCAPE to Keys.ESC, KeyEvent.KEYCODE_INSERT to Keys.INSERT,
            KeyEvent.KEYCODE_DPAD_UP to Keys.UP, KeyEvent.KEYCODE_DPAD_DOWN to Keys.DOWN,
            KeyEvent.KEYCODE_DPAD_LEFT to Keys.LEFT, KeyEvent.KEYCODE_DPAD_RIGHT to Keys.RIGHT,
            KeyEvent.KEYCODE_MOVE_HOME to Keys.HOME, KeyEvent.KEYCODE_MOVE_END to Keys.END,
            KeyEvent.KEYCODE_PAGE_UP to Keys.PAGE_UP, KeyEvent.KEYCODE_PAGE_DOWN to Keys.PAGE_DOWN,
        ) + (0..11).associate { KeyEvent.KEYCODE_F1 + it to Keys.function(it + 1) }
    }
}
