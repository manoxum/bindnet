package com.bindnet.node.ui.pairing

import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.unit.dp
import com.bindnet.node.R
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin

private val rings = listOf(0.56f, 0.78f, 0.99f)

/** Direção e anel de cada computador encontrado, só para o desenho. */
private val spots = listOf(-38f to 0.78f, 152f to 0.99f, 214f to 0.78f, 40f to 0.99f)

/** O logótipo num radar: varre enquanto procura e acende um ponto por computador. */
@Composable
fun Radar(searching: Boolean, found: Int) {
    val color = MaterialTheme.colorScheme.primary
    val sweep by animateFloatAsState(if (searching) 1f else 0f, tween(500), label = "varrimento")
    val shown by animateFloatAsState(if (searching) 0f else 1f, tween(600), label = "pontos")
    Box(Modifier.size(228.dp), Alignment.Center) {
        Canvas(Modifier.fillMaxSize()) {
            val outer = size.minDimension / 2
            drawCircle(Brush.radialGradient(listOf(color.copy(alpha = 0.20f), Color.Transparent), center, outer), outer)
            rings.forEachIndexed { index, ring -> drawCircle(color.copy(alpha = 0.34f - index * 0.10f), outer * ring - 1.dp.toPx(), style = Stroke(1.dp.toPx())) }
            spots.take(found).forEach { (angle, ring) -> spot(color, angle, outer * ring - 1.dp.toPx(), shown) }
        }
        if (sweep > 0f) Sweep(color, sweep)
        Box(Modifier.size(104.dp).background(Color(0xFFF4F8F5), CircleShape), Alignment.Center) {
            Image(painterResource(R.drawable.ic_logo), null, Modifier.size(66.dp))
        }
    }
}

/** Animação à parte: parada, não obriga a redesenhar o ecrã. */
@Composable
private fun Sweep(color: Color, strength: Float) {
    val motion = rememberInfiniteTransition(label = "radar")
    val angle by motion.animateFloat(0f, 360f, infiniteRepeatable(tween(2600, easing = LinearEasing)), "ângulo")
    Canvas(Modifier.fillMaxSize()) {
        rotate(angle) {
            drawCircle(Brush.sweepGradient(0f to Color.Transparent, 0.72f to Color.Transparent, 1f to color.copy(alpha = 0.42f * strength)))
        }
    }
}

private fun DrawScope.spot(color: Color, degrees: Float, radius: Float, shown: Float) {
    val angle = degrees * PI.toFloat() / 180
    val at = Offset(center.x + radius * cos(angle), center.y + radius * sin(angle))
    drawCircle(color.copy(alpha = 0.22f * shown), 11.dp.toPx() * shown, at)
    drawCircle(color.copy(alpha = shown), 5.dp.toPx() * shown, at)
}
