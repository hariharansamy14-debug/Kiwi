/* Embeds the linked Go kernel image (flat binary) into the boot image. */
.section .goimage, "a"
.incbin "build/go.bin"
