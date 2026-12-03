// GoobKit tokens for the Android apps (Jetpack Compose): the same colours, type, spacing and radii as
// ui/src/tokens.css, so the phone apps match the desktop ones. Change both together; `npm test` in ui/ compares
// the colours here with tokens.css and fails if they drift.
//
// Copy this file into the app (package name to suit), then wrap the UI in GoobTheme { … }. Read values through
// GoobTheme.colors / GoobTheme.spacing etc. CSS px map to dp, and font px map to sp.

package dev.goob.kit

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** The accent palette. Each app picks one (GoobMessages blue, GoobLink teal, …). */
enum class GoobAccent { Blue, Teal, Green, Indigo, Purple, Pink, Orange }

@Immutable
data class GoobColors(
    val accent: Color,
    val onAccent: Color,
    val bg: Color,
    val surface: Color,
    val raised: Color,
    val separator: Color,
    val fill: Color,
    val hover: Color,
    val pressed: Color,
    val text: Color,
    val text2: Color,
    val text3: Color,
    val field: Color,
    val fieldBorder: Color,
    val notice: Color,
    val onNotice: Color,
    val errorBg: Color,
    val onError: Color,
    val danger: Color,
    val onDanger: Color,
    val success: Color,
    val isDark: Boolean,
)

object GoobPalette {
    // tokens: palette-light
    val BlueLight = Color(0xFF0A7CFF)
    val TealLight = Color(0xFF0E8A9C)
    val GreenLight = Color(0xFF1A8A4C)
    val IndigoLight = Color(0xFF5856D6)
    val PurpleLight = Color(0xFF9B3FD0)
    val PinkLight = Color(0xFFD92C5F)
    val OrangeLight = Color(0xFFC75F00)
    val RedLight = Color(0xFFE5302A)
    val GrayLight = Color(0xFF8A8A8F)

    // tokens: palette-dark
    val BlueDark = Color(0xFF0A7CFF)
    val TealDark = Color(0xFF15959F)
    val GreenDark = Color(0xFF2A9D5C)
    val IndigoDark = Color(0xFF6E6CF0)
    val PurpleDark = Color(0xFFB45EE8)
    val PinkDark = Color(0xFFE2457A)
    val OrangeDark = Color(0xFFD96A08)
    val RedDark = Color(0xFFFF453A)
    val GrayDark = Color(0xFF6E6E73)

    fun accent(a: GoobAccent, dark: Boolean): Color = when (a) {
        GoobAccent.Blue -> if (dark) BlueDark else BlueLight
        GoobAccent.Teal -> if (dark) TealDark else TealLight
        GoobAccent.Green -> if (dark) GreenDark else GreenLight
        GoobAccent.Indigo -> if (dark) IndigoDark else IndigoLight
        GoobAccent.Purple -> if (dark) PurpleDark else PurpleLight
        GoobAccent.Pink -> if (dark) PinkDark else PinkLight
        GoobAccent.Orange -> if (dark) OrangeDark else OrangeLight
    }
}

fun goobLightColors(accent: GoobAccent = GoobAccent.Blue) = GoobColors(
    accent = GoobPalette.accent(accent, dark = false),
    onAccent = Color(0xFFFFFFFF),
    // tokens: light
    bg = Color(0xFFFFFFFF),
    surface = Color(0xFFF2F2F4),
    raised = Color(0xFFFFFFFF),
    separator = Color(0xFFDEDEE2),
    fill = Color(0xFFE9E9EB),
    hover = Color(0x0B000000),   // rgba(0, 0, 0, 0.045)
    pressed = Color(0x17000000), // rgba(0, 0, 0, 0.09)
    text = Color(0xFF1C1C1E),
    text2 = Color(0xFF6E6E73),
    text3 = Color(0xFFA1A1A6),
    field = Color(0xFFFFFFFF),
    fieldBorder = Color(0xFFD1D1D6),
    notice = Color(0xFFFFF4D6),
    onNotice = Color(0xFF6B4E00),
    errorBg = Color(0xFFFFE5E3),
    onError = Color(0xFF9F1D17),
    // end tokens
    danger = GoobPalette.RedLight,
    onDanger = Color(0xFFFFFFFF),
    success = GoobPalette.GreenLight,
    isDark = false,
)

fun goobDarkColors(accent: GoobAccent = GoobAccent.Blue) = GoobColors(
    accent = GoobPalette.accent(accent, dark = true),
    onAccent = Color(0xFFFFFFFF),
    // tokens: dark
    bg = Color(0xFF1E1E1E),
    surface = Color(0xFF262628),
    raised = Color(0xFF2C2C2E),
    separator = Color(0xFF38383A),
    fill = Color(0xFF3B3B3D),
    hover = Color(0x0FFFFFFF),   // rgba(255, 255, 255, 0.06)
    pressed = Color(0x1CFFFFFF), // rgba(255, 255, 255, 0.11)
    text = Color(0xFFF5F5F7),
    text2 = Color(0xFFA1A1A6),
    text3 = Color(0xFF6E6E73),
    field = Color(0xFF2C2C2E),
    fieldBorder = Color(0xFF48484A),
    notice = Color(0xFF3A3000),
    onNotice = Color(0xFFFFD76A),
    errorBg = Color(0xFF3D1614),
    onError = Color(0xFFFF9D97),
    // end tokens
    danger = GoobPalette.RedDark,
    onDanger = Color(0xFFFFFFFF),
    success = GoobPalette.GreenDark,
    isDark = true,
)

/** Spacing: a 4dp grid with 2dp and 6dp for tight spots (CSS --space-1 … --space-8). */
object GoobSpacing {
    val s1 = 2.dp
    val s2 = 4.dp
    val s3 = 6.dp
    val s4 = 8.dp
    val s5 = 12.dp
    val s6 = 16.dp
    val s7 = 24.dp
    val s8 = 32.dp
}

/** Corner radii (CSS --radius-*). */
object GoobRadii {
    val xs = RoundedCornerShape(4.dp)
    val sm = RoundedCornerShape(6.dp)
    val md = RoundedCornerShape(8.dp)
    val lg = RoundedCornerShape(10.dp)
    val xl = RoundedCornerShape(14.dp)
    val bubble = RoundedCornerShape(18.dp)
    val full = RoundedCornerShape(percent = 50)
}

/** Type scale (CSS --text-*). The system font (Roboto) stands in for the desktop's system UI font. */
object GoobType {
    val xs = TextStyle(fontSize = 11.sp, lineHeight = 14.sp)
    val sm = TextStyle(fontSize = 12.sp, lineHeight = 15.sp)
    val md = TextStyle(fontSize = 13.sp, lineHeight = 17.sp)
    val base = TextStyle(fontSize = 14.sp, lineHeight = 20.sp)
    val lg = TextStyle(fontSize = 15.sp, lineHeight = 21.sp)
    val xl = TextStyle(fontSize = 17.sp, lineHeight = 22.sp, fontWeight = FontWeight.SemiBold)
    val xxl = TextStyle(fontSize = 21.sp, lineHeight = 26.sp, fontWeight = FontWeight.SemiBold)
    val groupTitle = sm.copy(fontWeight = FontWeight.SemiBold)
}

/** Motion durations in milliseconds (CSS --duration-*). */
object GoobMotion {
    const val FAST = 120
    const val NORMAL = 180
    const val SLOW = 300
}

private val LocalGoobColors = staticCompositionLocalOf { goobLightColors() }

object GoobTheme {
    val colors: GoobColors @Composable get() = LocalGoobColors.current
    val spacing = GoobSpacing
    val radii = GoobRadii
    val type = GoobType
}

/**
 * Wraps the app in the Goob colours. Also sets a matching Material 3 colour scheme, so stock Material components
 * (dialogs, text fields) pick up the accent and surfaces without restyling.
 */
@Composable
fun GoobTheme(accent: GoobAccent, dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    val c = if (dark) goobDarkColors(accent) else goobLightColors(accent)
    val material = if (dark) {
        darkColorScheme(
            primary = c.accent, onPrimary = c.onAccent, background = c.bg, onBackground = c.text,
            surface = c.bg, onSurface = c.text, surfaceVariant = c.surface, onSurfaceVariant = c.text2,
            outline = c.fieldBorder, outlineVariant = c.separator, error = c.danger, onError = c.onDanger,
        )
    } else {
        lightColorScheme(
            primary = c.accent, onPrimary = c.onAccent, background = c.bg, onBackground = c.text,
            surface = c.bg, onSurface = c.text, surfaceVariant = c.surface, onSurfaceVariant = c.text2,
            outline = c.fieldBorder, outlineVariant = c.separator, error = c.danger, onError = c.onDanger,
        )
    }
    CompositionLocalProvider(LocalGoobColors provides c) {
        MaterialTheme(colorScheme = material, content = content)
    }
}
