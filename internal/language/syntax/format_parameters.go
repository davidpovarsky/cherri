package syntax

func (f *Formatter) formatParameter(parameter *ParameterDecl) {
	f.buf.WriteString(parameter.Name)
	if parameter.Optional {
		f.buf.WriteString("?")
	}
	if parameter.TypeExpr != nil {
		f.buf.WriteString(": ")
		f.buf.WriteString(formatTypeAnnotation(parameter.TypeExpr))
	}
	if parameter.DefaultExpr != nil {
		f.buf.WriteString(" = ")
		f.formatExpression(parameter.DefaultExpr)
	}
}
