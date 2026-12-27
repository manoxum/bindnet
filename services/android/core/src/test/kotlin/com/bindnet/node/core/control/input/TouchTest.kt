package com.bindnet.node.core.control.input

import com.bindnet.node.core.control.MediaPacket
import com.bindnet.node.core.control.picture.AnnexB
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class TouchTest {
    private val log = mutableListOf<String>()
    private val pad = Touchpad(object : PadOutput {
        override fun move(dx: Float, dy: Float) { log += "move ${dx.toInt()} ${dy.toInt()}" }
        override fun scroll(dx: Int, dy: Int) { log += "scroll $dx $dy" }
        override fun button(code: Int, down: Boolean) { log += (if (down) "+" else "-") + if (code == Keys.LEFT_BUTTON) "L" else "R" }
        override fun grabbed() { log += "grab" }
    })
    private val direct = DirectTouch(object : DirectOutput {
        override fun point(x: Float, y: Float) { log += "at ${x.toInt()} ${y.toInt()}" }
        override fun button(code: Int, down: Boolean) { log += (if (down) "+" else "-") + if (code == Keys.LEFT_BUTTON) "L" else "R" }
        override fun zoom(x: Float, y: Float, scale: Float, dx: Float, dy: Float) { log += "zoom $scale" }
        override fun grabbed() { log += "grab" }
    })

    private fun TouchReader.at(now: Long, vararg xy: Pair<Int, Int>) =
        update(xy.mapIndexed { index, (x, y) -> Finger(index.toLong(), x.toFloat(), y.toFloat()) }, now)

    private fun expect(vararg expected: String) {
        assertEquals(expected.toList(), log)
        log.clear()
    }

    @Test fun slowMovesArePreciseAndFastOnesAccelerate() {
        pad.at(0, 0 to 0)
        pad.at(100, 10 to 0)
        pad.at(200, 20 to 0)
        pad.at(210, 40 to 0)
        pad.at(220)
        expect("move 10 0", "move 64 0")
        assertNull(pad.nextTick)
    }

    @Test fun tapClicksAtOnceAndReleasesAfterAMoment() {
        pad.at(0, 0 to 0)
        pad.at(80)
        expect("+L")
        pad.tick(checkNotNull(pad.nextTick))
        expect("-L")
        assertNull(pad.nextTick)
    }

    @Test fun twoTapsAreADoubleClick() {
        pad.at(0, 0 to 0); pad.at(60)
        pad.at(150, 0 to 0); pad.at(200)
        pad.tick(1000)
        expect("+L", "-L", "+L", "-L")
    }

    @Test fun tapThenDragKeepsTheButton() {
        pad.at(0, 0 to 0); pad.at(60)
        pad.at(150, 0 to 0); pad.at(250, 10 to 0); pad.at(350, 20 to 0); pad.at(360)
        expect("+L", "grab", "move 10 0", "-L")
    }

    @Test fun holdingDrags() {
        pad.at(0, 0 to 0)
        pad.tick(450)
        pad.at(500, 10 to 0); pad.at(600, 20 to 0); pad.at(610)
        expect("+L", "grab", "move 10 0", "-L")
    }

    @Test fun twoFingersScrollOrRightClick() {
        pad.at(0, 0 to 0); pad.at(20, 0 to 0, 50 to 0); pad.at(80, 0 to 0); pad.at(90)
        expect("+R", "-R")
        pad.at(1000, 0 to 0, 50 to 0); pad.at(1010, 0 to 10, 50 to 10); pad.at(1020, 0 to 34, 50 to 34); pad.at(1030, 0 to 34); pad.at(1040, 0 to 90); pad.at(1050)
        expect("scroll 0 -120")
    }

    @Test fun directTouchClicksWhereItLands() {
        direct.at(0, 5 to 6); direct.at(50)
        direct.at(100, 0 to 0); direct.at(150, 20 to 0); direct.at(160)
        direct.at(200, 1 to 1); direct.tick(700); direct.at(800)
        direct.at(900, 0 to 0, 10 to 0); direct.at(910, 0 to 0, 20 to 0); direct.at(920)
        expect("at 5 6", "+L", "-L", "at 0 0", "+L", "at 20 0", "-L", "at 1 1", "+R", "-R", "grab", "zoom 2.0")
    }

    @Test fun findsTheParameterSets() {
        val picture = byteArrayOf(1, 0, 0, 0, 0, 0, 0, 0, 5) +
            byteArrayOf(0, 0, 0, 1, 9, 16, 0, 0, 0, 1, 0x67, 1, 2, 0, 0, 1, 0x68, 3, 0, 0, 0, 1, 0x65, 4)
        val (sps, pps) = AnnexB.parameterSets(MediaPacket.video(picture)!!)!!
        assertArrayEquals(byteArrayOf(0, 0, 0, 1, 0x67, 1, 2), sps)
        assertArrayEquals(byteArrayOf(0, 0, 0, 1, 0x68, 3), pps)
        assertNull(AnnexB.parameterSets(MediaPacket(0, byteArrayOf(0, 0, 1, 0x65, 4), 0)))
        assertTrue(MediaPacket.video(picture)!!.key)
    }
}
