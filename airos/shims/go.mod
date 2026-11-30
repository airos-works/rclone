// This go.mod only marks airos/shims as a separate module so that the go
// command doesn't treat the shims as packages of rclone itself ("./...").
// The files are compiled as part of the vendored modules they are copied
// into by airos/build.sh, and this file is not copied.
module github.com/rclone/rclone/airos/shims

go 1.26.0
