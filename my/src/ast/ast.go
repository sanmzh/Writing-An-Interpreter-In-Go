package ast

import "my/src/token"

type Node interface {
	TokenLiteral() string	// TokenLiteral()仅用于调试和测试
}

type Statement interface {
    Node 
    statementNode()
}

type Expression interface {
    Node
    expressionNode()
}

type Program struct {		// 这个Program节点将成为语法分析器生成的每个AST的根节点。
    Statements []Statement		// Program.Statements是一个切片，其中有实现Statement接口的AST节点。
}

func (p *Program) TokenLiteral() string {
    if len(p.Statements) > 0 {
        return p.Statements[0].TokenLiteral()
    } else {
        return ""
	}
}


type LetStatement struct {
	Token token.Token		// token.LET 词法单元
	Name *Identifier		// Identifier是AST节点，它表示一个标识符
	Value Expression			// Expression是AST节点，它表示一个表达式
}

func (ls *LetStatement) statementNode() {}
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }

type ReturnStatement struct {
	Token       token.Token // the 'return' token
	ReturnValue Expression   
}

func (rs *ReturnStatement) statementNode() {}
func (rs *ReturnStatement) TokenLiteral() string { return rs.Token.Literal }


type Identifier struct {
	Token token.Token		// token.IDENT 词法单元
	Value string
}	// 为了减少AST中各种类型节点的数量，在变量绑定中使用Identifier表示名称，之后在表示表达式中的标识符的时候，可以复用Identifier节点。

func (i *Identifier) expressionNode() {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
