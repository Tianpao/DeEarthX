package platform

type targetAnnoPair struct {
	name string
	elem []byte
}

func targetElem(tag byte, index int) []byte { return append([]byte{tag}, u2(index)...) }
func targetArray(elems ...[]byte) []byte {
	b := append([]byte{'['}, u2(len(elems))...)
	for _, e := range elems {
		b = append(b, e...)
	}
	return b
}
func targetAnnotation(c *cp, desc string, pairs ...targetAnnoPair) []byte {
	b := append(u2(c.addUtf8(desc)), u2(len(pairs))...)
	for _, pair := range pairs {
		b = append(b, u2(c.addUtf8(pair.name))...)
		b = append(b, pair.elem...)
	}
	return b
}
func targetInt(c *cp, value int) int {
	i := c.n
	c.n++
	c.buf = append(c.buf, 3)
	c.buf = append(c.buf, u4(value)...)
	return i
}
func targetFixture() []byte {
	c := newCP()
	attr := c.addUtf8("RuntimeVisibleAnnotations")
	a := targetAnnotation(c, "Lorg/spongepowered/asm/mixin/Mixin;",
		targetAnnoPair{"value", targetArray(targetElem('c', c.addUtf8("Lnet/minecraft/client/Minecraft;")), targetElem('c', c.addUtf8("Lnet/minecraft/server/MinecraftServer;")))},
		targetAnnoPair{"targets", targetArray(targetElem('s', c.addUtf8("net.minecraft.client.gui.Gui$Inner")), targetElem('s', c.addUtf8("com/mojang/blaze3d/RenderSystem")))},
		targetAnnoPair{"remap", targetElem('Z', targetInt(c, 0))},
	)
	return buildClass(c, runtimeVisibleAnnos(attr, a))
}
