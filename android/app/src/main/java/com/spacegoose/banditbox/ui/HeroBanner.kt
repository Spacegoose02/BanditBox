package com.spacegoose.banditbox.ui

import android.graphics.Bitmap
import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.FilterQuality
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.MaterialTheme
import androidx.tv.material3.Text
import coil3.compose.AsyncImage
import coil3.request.ImageRequest
import com.spacegoose.banditbox.R

/** Height of the featured area at the top of the home screen. Kept short so two rows fit under it. */
val HERO_HEIGHT = 148.dp

private val ART_SHAPE = RoundedCornerShape(18.dp)

/**
 * What the featured area shows: the focused app or program. [image] is an app's banner or
 * icon already in memory; [imageUri] is a program's poster, loaded through Coil.
 */
@Immutable
class HeroItem(
    val key: String,
    val title: String,
    /** Small accent line above the title, such as the row's name. */
    val caption: String?,
    /** A line under the title, such as a show's episode. */
    val detail: String? = null,
    val image: ImageBitmap? = null,
    /** False when [image] is an icon, not a 16:9 banner. */
    val imageIsBanner: Boolean = true,
    val imageUri: Any? = null,
) {
    override fun equals(other: Any?): Boolean =
        other is HeroItem && other.key == key && other.image === image && other.imageUri == imageUri && other.title == title
    override fun hashCode(): Int = key.hashCode()
}

/**
 * The featured area: title and caption on the left over a soft wash of the art. A program's
 * poster also shows sharp on the right; an app's banner doesn't, since the focused tile right
 * below already shows it. Crossfades as focus moves. [showHint] adds the "Press OK" line
 * under an app's name, for people still learning the remote.
 */
@Composable
fun HeroBanner(item: HeroItem?, showHint: Boolean, modifier: Modifier = Modifier) {
    Box(modifier.fillMaxWidth().height(HERO_HEIGHT)) {
        Crossfade(targetState = item, animationSpec = tween(durationMillis = 320), label = "hero") { shown ->
            if (shown != null) HeroContent(shown, showHint)
        }
    }
}

@Composable
private fun HeroContent(item: HeroItem, showHint: Boolean) {
    val accent = MaterialTheme.colorScheme.primary
    val hasPoster = item.imageUri != null
    Box(Modifier.fillMaxSize()) {
        // The wash: the art, shrunk to a few pixels and stretched back up, faded out to the left
        // and bottom. Stretching a tiny copy blurs it for free, with no RenderEffect pass on
        // every focus move, and looks the same on Android 11.
        Box(
            Modifier
                .align(Alignment.CenterEnd)
                .fillMaxHeight()
                .fillMaxWidth(0.75f)
                .graphicsLayer(compositingStrategy = CompositingStrategy.Offscreen, alpha = 0.5f)
                .drawWithContent {
                    drawContent()
                    drawRect(Brush.horizontalGradient(0f to Color.Transparent, 0.6f to Color.Black), blendMode = BlendMode.DstIn)
                    drawRect(Brush.verticalGradient(0.5f to Color.Black, 1f to Color.Transparent), blendMode = BlendMode.DstIn)
                },
        ) {
            if (item.imageIsBanner && (item.image != null || item.imageUri != null)) {
                HeroWash(item, Modifier.fillMaxSize())
            } else {
                Box(Modifier.fillMaxSize().background(Brush.radialGradient(listOf(accent.copy(alpha = 0.6f), Color.Transparent))))
            }
        }

        Column(
            modifier = Modifier
                .align(Alignment.CenterStart)
                .fillMaxWidth(if (hasPoster) 0.55f else 0.7f)
                .padding(start = SCREEN_GUTTER),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            item.caption?.let {
                Text(
                    text = it.uppercase(),
                    style = MaterialTheme.typography.labelLarge.copy(fontWeight = FontWeight.Bold, letterSpacing = 2.sp),
                    color = accent,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Text(
                text = item.title,
                style = MaterialTheme.typography.displaySmall.copy(fontWeight = FontWeight.SemiBold),
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            val detail = item.detail ?: if (showHint) stringResource(R.string.hero_hint) else null
            if (detail != null) {
                Text(
                    text = detail,
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurface.copy(alpha = 0.7f),
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }

        // A program's poster, sharp, as a floating card.
        if (hasPoster) {
            Box(
                Modifier
                    .align(Alignment.CenterEnd)
                    .padding(end = SCREEN_GUTTER, top = 10.dp, bottom = 10.dp)
                    .fillMaxHeight()
                    .aspectRatio(16f / 9f)
                    .shadow(elevation = 20.dp, shape = ART_SHAPE, ambientColor = accent, spotColor = accent)
                    .clip(ART_SHAPE)
                    .background(MaterialTheme.colorScheme.surfaceVariant),
                contentAlignment = Alignment.Center,
            ) {
                AsyncImage(
                    model = item.imageUri,
                    contentDescription = null,
                    imageLoader = Posters.loader(LocalContext.current),
                    contentScale = ContentScale.Crop,
                    modifier = Modifier.fillMaxSize(),
                )
            }
        }
    }
}

/** The art at [WASH_W] x [WASH_H] pixels, drawn stretched with bilinear filtering. */
@Composable
private fun HeroWash(item: HeroItem, modifier: Modifier) {
    val image = item.image
    if (image != null) {
        val tiny = remember(image) { shrink(image) }
        Image(bitmap = tiny, contentDescription = null, contentScale = ContentScale.Crop, filterQuality = FilterQuality.Low, modifier = modifier)
    } else if (item.imageUri != null) {
        val context = LocalContext.current
        val request = remember(item.imageUri) {
            ImageRequest.Builder(context).data(item.imageUri).size(WASH_W, WASH_H).build()
        }
        AsyncImage(
            model = request,
            contentDescription = null,
            imageLoader = Posters.loader(context),
            contentScale = ContentScale.Crop,
            filterQuality = FilterQuality.Low,
            modifier = modifier,
        )
    }
}

/** Two halving steps before the last one keep the tiny copy smooth instead of speckled. */
private fun shrink(image: ImageBitmap): ImageBitmap {
    var bitmap: Bitmap = image.asAndroidBitmap()
    while (bitmap.width > WASH_W * 4) {
        bitmap = Bitmap.createScaledBitmap(bitmap, bitmap.width / 2, (bitmap.height / 2).coerceAtLeast(1), true)
    }
    return Bitmap.createScaledBitmap(bitmap, WASH_W, WASH_H, true).asImageBitmap()
}

private const val WASH_W = 32
private const val WASH_H = 18
