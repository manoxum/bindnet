package com.bindnet.node.ui.home

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.bindnet.node.R

enum class OrbState { OFF, WAITING, ON }

/** Botão principal: o logótipo com ondas que mostram o estado da ligação. */
@Composable
fun ConnectionOrb(state: OrbState, enabled: Boolean, onClick: () -> Unit) {
    val haptics = LocalHapticFeedback.current
    val interaction = remember { MutableInteractionSource() }
    val pressed by interaction.collectIsPressedAsState()
    val scale by animateFloatAsState(if (pressed) 0.94f else 1f, spring(Spring.DampingRatioMediumBouncy), label = "toque")
    val accent by animateColorAsState(
        when (state) {
            OrbState.OFF -> MaterialTheme.colorScheme.outline
            OrbState.WAITING -> Color(0xFFE0A93B)
            OrbState.ON -> MaterialTheme.colorScheme.primary
        }, tween(600), label = "cor",
    )
    Box(Modifier.size(230.dp), Alignment.Center) {
        if (state == OrbState.OFF) Halo(accent) else Waves(accent, state)
        Box(
            Modifier.scale(scale).size(132.dp).clip(CircleShape).clickable(
                interaction, null, enabled, if (state == OrbState.OFF) "Ligar" else "Desligar", Role.Button,
            ) {
                haptics.performHapticFeedback(HapticFeedbackType.LongPress)
                onClick()
            },
            Alignment.Center,
        ) {
            Canvas(Modifier.fillMaxSize()) {
                drawCircle(Color(0xFFF4F8F5))
                drawCircle(accent, size.minDimension / 2 - 2.dp.toPx(), style = Stroke(3.dp.toPx()))
            }
            Image(painterResource(R.drawable.ic_logo), null, Modifier.size(84.dp))
        }
    }
}

@Composable
private fun Halo(color: Color) = Canvas(Modifier.fillMaxSize()) {
    listOf(0.74f, 0.94f).forEachIndexed { index, ring ->
        drawCircle(color.copy(alpha = 0.28f - index * 0.14f), size.minDimension / 2 * ring, style = Stroke(1.5.dp.toPx()))
    }
}

/** Ondas que se afastam (ligado) ou um arco a rodar (à espera). */
@Composable
private fun Waves(color: Color, state: OrbState) {
    val motion = rememberInfiniteTransition(label = "ondas")
    val time by motion.animateFloat(0f, 1f, infiniteRepeatable(tween(if (state == OrbState.ON) 3600 else 1400, easing = LinearEasing), RepeatMode.Restart), "tempo")
    Canvas(Modifier.fillMaxSize()) {
        val outer = size.minDimension / 2
        val inner = 62.dp.toPx()
        drawCircle(Brush.radialGradient(listOf(color.copy(alpha = 0.30f), Color.Transparent), center, outer), outer)
        if (state == OrbState.ON) {
            repeat(3) { index ->
                val progress = (time + index / 3f) % 1f
                drawCircle(color.copy(alpha = (1f - progress) * 0.55f), inner + (outer - inner) * progress, style = Stroke(2.dp.toPx()))
            }
        } else {
            val radius = inner + 14.dp.toPx()
            drawArc(
                color, time * 360f, 90f, false, Offset(center.x - radius, center.y - radius),
                androidx.compose.ui.geometry.Size(radius * 2, radius * 2), style = Stroke(4.dp.toPx(), cap = StrokeCap.Round),
            )
        }
    }
}
