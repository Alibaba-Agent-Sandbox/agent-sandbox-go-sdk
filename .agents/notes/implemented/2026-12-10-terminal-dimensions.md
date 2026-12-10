# Terminal dimensions

PTY.Create and PTY.Resize pass the supplied rows and columns to envd. Both fields use protobuf uint32. The pinned Python client sends zero-valued dimensions, and envd can accept them or return a service error. The previous Go-only positivity check prevented applications from receiving that result.
