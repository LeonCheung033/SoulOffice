/**
 * @author: Leon Cheung
 * @email: leon.loeng.cheung@gmail.com
 */

package xerr

import (
	"fmt"

	"github.com/pkg/errors"
)

func WithMessagef(err error, format string, args ...interface{}) error {
	return errors.WithMessage(err, fmt.Sprintf(format, args...))
}
