package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// JumpHistoryController lets the user go back and forward through the jumps to
// the origins of lines that a list of commits made. It is attached to the list,
// and to the files panel, whose jumps the commits panel records. The main view
// offers the same keys while it shows the diff of one of them (see
// MainViewController).
type JumpHistoryController struct {
	baseController
	c *ControllerCommon

	context types.Context
	// The list of commits whose jump history the keys go through
	list types.Context
}

var _ types.IController = &JumpHistoryController{}

func NewJumpHistoryController(c *ControllerCommon, context types.Context, list types.Context) *JumpHistoryController {
	return &JumpHistoryController{
		baseController: baseController{},
		c:              c,
		context:        context,
		list:           list,
	}
}

func (self *JumpHistoryController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	return jumpHistoryBindings(self.c, opts, func() types.Context { return self.list })
}

func (self *JumpHistoryController) Context() types.Context {
	return self.context
}

// jumpHistoryBindings returns the bindings for going back and forward through the
// jump history of the list that list returns, which is nil where there is none.
func jumpHistoryBindings(
	c *ControllerCommon, opts types.KeybindingsOpts, list func() types.Context,
) []*types.Binding {
	describe := func(description string) func() string {
		return func() string {
			if list() == nil {
				return ""
			}
			return description
		}
	}

	return []*types.Binding{
		{
			Keys: opts.GetKeys(opts.Config.Universal.JumpBack),
			Handler: func() error {
				if list := list(); list != nil {
					c.Helpers().CommitJump.GoBackInJumpHistory(list)
				}
				return nil
			},
			Description:     c.Tr.JumpBack,
			DescriptionFunc: describe(c.Tr.JumpBack),
			GetDisabledReason: func() *types.DisabledReason {
				if list := list(); list != nil && !c.Helpers().CommitJump.JumpHistoryOf(list).CanGoBack() {
					return &types.DisabledReason{Text: c.Tr.NoJumpToGoBackTo}
				}
				return nil
			},
			Tooltip: c.Tr.JumpBackTooltip,
		},
		{
			Keys: opts.GetKeys(opts.Config.Universal.JumpForward),
			Handler: func() error {
				if list := list(); list != nil {
					c.Helpers().CommitJump.GoForwardInJumpHistory(list)
				}
				return nil
			},
			Description:     c.Tr.JumpForward,
			DescriptionFunc: describe(c.Tr.JumpForward),
			GetDisabledReason: func() *types.DisabledReason {
				if list := list(); list != nil && !c.Helpers().CommitJump.JumpHistoryOf(list).CanGoForward() {
					return &types.DisabledReason{Text: c.Tr.NoJumpToGoForwardTo}
				}
				return nil
			},
			Tooltip: c.Tr.JumpForwardTooltip,
		},
	}
}
