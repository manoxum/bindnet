package com.bindnet.node.ui.design

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

// Cores do logótipo do Bindnet: verde-escuro, verde e lima.
val Ink = Color(0xFF0B2B24)
val Green = Color(0xFF1E8A64)
val Lime = Color(0xFFB8F24A)
private val Paper = Color(0xFFF4F8F5)
private val Night = Color(0xFF071613)

private val Light = lightColorScheme(
    primary = Color(0xFF17714F), onPrimary = Color.White,
    primaryContainer = Color(0xFFD3EBDD), onPrimaryContainer = Ink,
    secondary = Green, onSecondary = Color.White,
    secondaryContainer = Color(0xFFDDEBE3), onSecondaryContainer = Ink,
    background = Paper, onBackground = Ink,
    surface = Paper, onSurface = Ink, onSurfaceVariant = Color(0xFF47605A),
    surfaceContainerLow = Color.White, surfaceContainer = Color.White,
    surfaceContainerHigh = Color(0xFFE9F1EC), surfaceContainerHighest = Color(0xFFE3ECE7),
    outline = Color(0xFF6F8A81), outlineVariant = Color(0xFFD5E2DB),
    error = Color(0xFFB3261E),
)

private val Dark = darkColorScheme(
    primary = Lime, onPrimary = Ink,
    primaryContainer = Color(0xFF1C4A3B), onPrimaryContainer = Color(0xFFE6FBC4),
    secondary = Lime, onSecondary = Ink,
    secondaryContainer = Color(0xFF173C31), onSecondaryContainer = Paper,
    background = Night, onBackground = Paper,
    surface = Night, onSurface = Paper, onSurfaceVariant = Color(0xFFA9C1B8),
    surfaceContainerLow = Color(0xFF0C211C), surfaceContainer = Color(0xFF0E2620),
    surfaceContainerHigh = Color(0xFF123028), surfaceContainerHighest = Color(0xFF173A31),
    outline = Color(0xFF7C978D), outlineVariant = Color(0xFF1F4138),
    error = Color(0xFFFFB4AB),
)

private val Type = Typography().run {
    fun TextStyle.tight(weight: FontWeight, spacing: Float) = copy(fontWeight = weight, letterSpacing = spacing.sp)
    copy(
        headlineMedium = headlineMedium.tight(FontWeight.SemiBold, -0.6f),
        headlineSmall = headlineSmall.tight(FontWeight.SemiBold, -0.4f),
        titleLarge = titleLarge.tight(FontWeight.SemiBold, -0.3f),
        titleMedium = titleMedium.tight(FontWeight.SemiBold, -0.1f),
    )
}

private val Rounded = Shapes(
    small = RoundedCornerShape(8.dp),
    medium = RoundedCornerShape(10.dp),
    large = RoundedCornerShape(14.dp),
    extraLarge = RoundedCornerShape(18.dp),
)

@Composable
fun BindnetTheme(content: @Composable () -> Unit) =
    MaterialTheme(if (isSystemInDarkTheme()) Dark else Light, Rounded, Type, content)
