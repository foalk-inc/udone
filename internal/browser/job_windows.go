package browser

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// tie puts p in a job that Windows ends, with every process p starts, once
// udone has gone, even killed: a browser must not outlive the run. The
// returned function ends the job now.
func tie(p *os.Process) (untie func() error, err error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE},
	}
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return nil, errors.Join(err, windows.CloseHandle(job))
	}
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(p.Pid))
	if err != nil {
		return nil, errors.Join(err, windows.CloseHandle(job))
	}
	defer func() { err = errors.Join(err, windows.CloseHandle(process)) }()
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		return nil, errors.Join(err, windows.CloseHandle(job))
	}
	return func() error { return windows.CloseHandle(job) }, nil
}
