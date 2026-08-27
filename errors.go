package hashlane
import "errors"
var (
        ErrClosed = errors.New("hashlane: closed")
        ErrInvalid = errors.New("hashlane: invalid")
        ErrNotFound = errors.New("hashlane: not found")
        ErrConflict = errors.New("hashlane: conflict")
)
