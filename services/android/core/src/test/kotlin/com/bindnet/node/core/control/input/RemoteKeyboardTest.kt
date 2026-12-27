package com.bindnet.node.core.control.input

import com.bindnet.node.core.control.Frame
import org.junit.Assert.assertEquals
import org.junit.Test

class RemoteKeyboardTest {
    private val sent = mutableListOf<String>()
    private val keyboard = RemoteKeyboard { frame ->
        sent += if (frame.kind == Frame.TEXT) "«${String(frame.data)}»" else frame.codeAndState().let { (code, down) -> (if (down) "+" else "-") + code }
    }

    private fun expect(vararg expected: String) {
        assertEquals(expected.toList(), sent)
        sent.clear()
    }

    @Test fun textGoesAsTextAndNewlinesAsEnter() {
        keyboard.commit("olá\nção")
        expect("«olá»", "+28", "-28", "«ção»")
    }

    @Test fun composingOnlySendsWhatChanged() {
        keyboard.compose("hel")
        keyboard.compose("hell")
        keyboard.commit("help ")
        keyboard.compose("x")
        expect("«hel»", "«l»", "+14", "-14", "«p »", "«x»")
    }

    @Test fun oneShotModifierMakesAShortcut() {
        keyboard.toggle(Keys.CTRL)
        keyboard.commit("cd")
        expect("+29", "+46", "-46", "-29", "«d»")
    }

    @Test fun lockedModifierStaysUntilReleased() {
        keyboard.toggle(Keys.ALT)
        keyboard.toggle(Keys.ALT)
        keyboard.tap(Keys.TAB)
        keyboard.tap(Keys.TAB)
        keyboard.toggle(Keys.ALT)
        expect("+56", "+15", "-15", "+15", "-15", "-56")
        assertEquals(88, Keys.function(12))
        assertEquals(59, Keys.function(1))
    }
}
