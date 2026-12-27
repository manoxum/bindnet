package com.bindnet.node.core.control.picture

import org.junit.Assert.assertEquals
import org.junit.Test

class PictureFrameTest {
    private val frame = PictureFrame(400f, 800f, 1920f, 1080f)

    @Test fun fitsAndMapsTouches() {
        assertEquals(400f, frame.shownWidth, 0.01f)
        assertEquals(225f, frame.shownHeight, 0.01f)
        assertEquals(0.5f to 0.5f, frame.share(200f, 400f))
        assertEquals(0f to 0f, frame.share(0f, 0f))
        assertEquals(0f to 0f, PictureFrame(1f, 1f, 0f, 0f).share(1f, 1f))
    }

    @Test fun zoomKeepsThePointUnderTheFingers() {
        val before = frame.share(120f, 420f)
        val near = frame.zoomed(120f, 420f, 5f, 0f, 0f)
        val after = near.share(120f, 420f)
        assertEquals(before.first, after.first, 0.001f)
        assertEquals(before.second, after.second, 0.001f)
        val moved = near.zoomed(120f, 420f, 1f, 9999f, 9999f)
        assertEquals(0f, moved.left, 0.01f)
        assertEquals(frame, moved.zoomed(0f, 0f, 0.01f, 0f, 0f))
    }
}
