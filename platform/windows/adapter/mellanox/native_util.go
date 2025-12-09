package mellanox

import (
	"fmt"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows/registry"
)

type NetworkAdapter struct {
	Name                 string
	InterfaceIndex       int32
	Status               string
	MacAddress           string
	LinkSpeed            uint64
	InterfaceDescription string
	DeviceID             string
}

type NetAdapterAdvancedProperty struct {
	Name                 string
	DisplayName          string
	DisplayValue         string
	RegistryKeyword      string
	RegistryValue        []string
	InterfaceDescription string
}

// GetNetAdapter retrieves all network adapters.
// Equivalent to PowerShell: Get-NetAdapter
func GetNetAdapter() ([]NetworkAdapter, error) {
	conn, err := initWMI("root\\StandardCimv2")
	if err != nil {
		return nil, err
	}
	defer conn.release()

	// Query network adapters
	resultRaw, err := oleutil.CallMethod(conn.service, "ExecQuery", "SELECT * FROM MSFT_NetAdapter")
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	result := resultRaw.ToIDispatch()
	defer result.Release()

	// Get count of results
	countVar, err := oleutil.GetProperty(result, "Count")
	if err != nil {
		return nil, fmt.Errorf("failed to get count: %v", err)
	}
	count := int(countVar.Val)

	var adapters []NetworkAdapter

	// Iterate through results
	for i := 0; i < count; i++ {
		itemRaw, err := oleutil.CallMethod(result, "ItemIndex", i)
		if err != nil {
			continue
		}
		item := itemRaw.ToIDispatch()

		adapter := NetworkAdapter{}

		if name, err := oleutil.GetProperty(item, "Name"); err == nil {
			adapter.Name = name.ToString()
		}
		if idx, err := oleutil.GetProperty(item, "InterfaceIndex"); err == nil {
			if val := idx.Value(); val != nil {
				if intVal, ok := val.(int32); ok {
					adapter.InterfaceIndex = intVal
				}
			}
		}
		if status, err := oleutil.GetProperty(item, "Status"); err == nil {
			adapter.Status = status.ToString()
		}
		if mac, err := oleutil.GetProperty(item, "PermanentAddress"); err == nil {
			adapter.MacAddress = mac.ToString()
		}
		if speed, err := oleutil.GetProperty(item, "LinkSpeed"); err == nil {
			if val := speed.Value(); val != nil {
				if uint64Val, ok := val.(uint64); ok {
					adapter.LinkSpeed = uint64Val
				}
			}
		}
		if desc, err := oleutil.GetProperty(item, "InterfaceDescription"); err == nil {
			adapter.InterfaceDescription = desc.ToString()
		}
		if deviceID, err := oleutil.GetProperty(item, "DeviceID"); err == nil {
			adapter.DeviceID = deviceID.ToString()
		}

		adapters = append(adapters, adapter)
		item.Release()
	}

	return adapters, nil
}

// GetNetAdapterAdvancedProperty retrieves advanced properties for all network adapters.
// Equivalent to PowerShell: Get-NetAdapterAdvancedProperty
func GetNetAdapterAdvancedProperty() ([]NetAdapterAdvancedProperty, error) {
	conn, err := initWMI("root\\StandardCimv2")
	if err != nil {
		return nil, err
	}
	defer conn.release()

	// Query all advanced properties
	resultRaw, err := oleutil.CallMethod(conn.service, "ExecQuery",
		"SELECT * FROM MSFT_NetAdapterAdvancedPropertySettingData")
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	result := resultRaw.ToIDispatch()
	defer result.Release()

	// Get count of results
	countVar, err := oleutil.GetProperty(result, "Count")
	if err != nil {
		return nil, fmt.Errorf("failed to get count: %v", err)
	}
	count := int(countVar.Val)

	var properties []NetAdapterAdvancedProperty

	// Iterate through results
	for i := 0; i < count; i++ {
		itemRaw, err := oleutil.CallMethod(result, "ItemIndex", i)
		if err != nil {
			continue
		}
		item := itemRaw.ToIDispatch()

		prop := NetAdapterAdvancedProperty{}

		if name, err := oleutil.GetProperty(item, "Name"); err == nil {
			prop.Name = name.ToString()
		}
		if displayName, err := oleutil.GetProperty(item, "DisplayName"); err == nil {
			prop.DisplayName = displayName.ToString()
		}
		if displayValue, err := oleutil.GetProperty(item, "DisplayValue"); err == nil {
			prop.DisplayValue = displayValue.ToString()
		}
		if keyword, err := oleutil.GetProperty(item, "RegistryKeyword"); err == nil {
			prop.RegistryKeyword = keyword.ToString()
		}
		if regValue, err := oleutil.GetProperty(item, "RegistryValue"); err == nil {
			if regValue.Value() != nil {
				prop.RegistryValue = []string{fmt.Sprintf("%v", regValue.Value())}
			}
		}
		if desc, err := oleutil.GetProperty(item, "InterfaceDescription"); err == nil {
			prop.InterfaceDescription = desc.ToString()
		}

		properties = append(properties, prop)
		item.Release()
	}

	return properties, nil
}

// RestartNetAdapter restarts a network adapter by disabling and re-enabling it.
// Equivalent to PowerShell: Restart-NetAdapter -Name 'AdapterName'
func RestartNetAdapter(adapterName string) error {
	conn, err := initWMI("root\\StandardCimv2")
	if err != nil {
		return err
	}
	defer conn.release()

	// Query for the adapter
	query := fmt.Sprintf("SELECT * FROM MSFT_NetAdapter WHERE Name = '%s'", adapterName)
	resultRaw, err := oleutil.CallMethod(conn.service, "ExecQuery", query)
	if err != nil {
		return fmt.Errorf("failed to execute query: %v", err)
	}
	result := resultRaw.ToIDispatch()
	defer result.Release()

	// Get count of results
	countVar, err := oleutil.GetProperty(result, "Count")
	if err != nil {
		return fmt.Errorf("failed to get count: %v", err)
	}
	count := int(countVar.Val)

	if count == 0 {
		return fmt.Errorf("adapter '%s' not found", adapterName)
	}

	// Get the first matching adapter
	itemRaw, err := oleutil.CallMethod(result, "ItemIndex", 0)
	if err != nil {
		return fmt.Errorf("failed to get adapter item: %v", err)
	}
	item := itemRaw.ToIDispatch()
	defer item.Release()

	// Disable the adapter
	disableResult, err := oleutil.CallMethod(item, "Disable")
	if err != nil {
		return fmt.Errorf("failed to disable adapter: %v", err)
	}
	if disableResult.Value() != nil {
		disableResult.Clear()
	}

	// Enable the adapter
	enableResult, err := oleutil.CallMethod(item, "Enable")
	if err != nil {
		return fmt.Errorf("failed to enable adapter: %v", err)
	}
	if enableResult.Value() != nil {
		enableResult.Clear()
	}

	return nil
}

// GetAllPNPDeviceIDs retrieves all PNP DeviceIDs for network devices matching a name pattern.
// Equivalent to PowerShell: Get-PnpDevice | Where-Object {$_.Class -eq 'Net' -and $_.Name -like 'pattern'}
func GetAllPNPDeviceIDs(namePattern string) ([]string, error) {
	conn, err := initWMI("root\\cimv2")
	if err != nil {
		return nil, err
	}
	defer conn.release()

	// Query for network PNP devices
	query := "SELECT * FROM Win32_PNPEntity WHERE PNPClass = 'Net'"
	resultRaw, err := oleutil.CallMethod(conn.service, "ExecQuery", query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	result := resultRaw.ToIDispatch()
	defer result.Release()

	// Get count of results
	countVar, err := oleutil.GetProperty(result, "Count")
	if err != nil {
		return nil, fmt.Errorf("failed to get count: %v", err)
	}
	count := int(countVar.Val)

	var deviceIDs []string

	// Iterate through results and collect matching device IDs
	for i := 0; i < count; i++ {
		itemRaw, err := oleutil.CallMethod(result, "ItemIndex", i)
		if err != nil {
			continue
		}
		item := itemRaw.ToIDispatch()

		// Get the Name property
		nameVar, err := oleutil.GetProperty(item, "Name")
		if err != nil {
			item.Release()
			continue
		}
		name := nameVar.ToString()

		// Check if name matches the pattern
		if matchWildcard(name, namePattern) {
			// Get the DeviceID
			deviceIDVar, err := oleutil.GetProperty(item, "DeviceID")
			if err == nil {
				deviceIDs = append(deviceIDs, deviceIDVar.ToString())
			}
		}

		item.Release()
	}

	if len(deviceIDs) == 0 {
		return nil, fmt.Errorf("no network devices found matching pattern '%s'", namePattern)
	}

	return deviceIDs, nil
}

// GetRegistryValue reads a registry value and returns it as a string.
// Equivalent to PowerShell: Get-ItemProperty -Path 'Registry::HKLM\...' -Name 'ValueName'
func GetRegistryValue(keyPath, valueName string) (string, error) {
	// Parse the registry path to determine the root key
	rootKey, subPath, err := parseRegistryPath(keyPath)
	if err != nil {
		return "", err
	}

	// Open the registry key
	key, err := registry.OpenKey(rootKey, subPath, registry.QUERY_VALUE)
	if err != nil {
		return "", fmt.Errorf("failed to open registry key: %v", err)
	}
	defer key.Close()

	// Try to read as string first
	strVal, _, err := key.GetStringValue(valueName)
	if err == nil {
		return strVal, nil
	}

	// If not a string, try DWORD
	dwordVal, _, err := key.GetIntegerValue(valueName)
	if err == nil {
		return fmt.Sprintf("%d", dwordVal), nil
	}

	// Try binary data
	binaryVal, _, err := key.GetBinaryValue(valueName)
	if err == nil {
		return fmt.Sprintf("%x", binaryVal), nil
	}

	return "", fmt.Errorf("failed to read registry value: %v", err)
}

// SetNetAdapterAdvancedProperty sets an advanced property on a network adapter.
// Equivalent to PowerShell: Set-NetAdapterAdvancedProperty -Name 'AdapterName' -RegistryKeyword 'Keyword' -RegistryValue Value
func SetNetAdapterAdvancedProperty(adapterName, registryKeyword string, registryValue interface{}) error {
	// Get the adapter's DeviceID (GUID)
	deviceID, err := getAdapterDeviceID(adapterName)
	if err != nil {
		return fmt.Errorf("failed to get adapter device ID: %v", err)
	}

	// Windows device class GUID for Network Adapters
	const networkAdapterClassGUID = "{4d36e972-e325-11ce-bfc1-08002be10318}"
	baseKey := `SYSTEM\CurrentControlSet\Control\Class\` + networkAdapterClassGUID

	// Open the network adapter class key
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, baseKey, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return fmt.Errorf("failed to open network adapter class registry key: %v", err)
	}
	defer key.Close()

	// Enumerate subkeys to find the one matching our adapter's DeviceID
	subKeyNames, err := key.ReadSubKeyNames(0)
	if err != nil {
		return fmt.Errorf("failed to enumerate adapter subkeys: %v", err)
	}

	// Find the adapter's registry key by matching NetCfgInstanceId with DeviceID
	var adapterKeyPath string
	for _, subKeyName := range subKeyNames {
		subKeyPath := baseKey + `\` + subKeyName
		subKey, err := registry.OpenKey(registry.LOCAL_MACHINE, subKeyPath, registry.QUERY_VALUE)
		if err != nil {
			continue
		}

		netCfgID, _, err := subKey.GetStringValue("NetCfgInstanceId")
		subKey.Close()

		if err == nil && netCfgID == deviceID {
			adapterKeyPath = subKeyPath
			break
		}
	}

	if adapterKeyPath == "" {
		return fmt.Errorf("could not find registry key for adapter '%s'", adapterName)
	}

	// Open the adapter's key with write permission
	adapterKey, err := registry.OpenKey(registry.LOCAL_MACHINE, adapterKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("failed to open adapter registry key for writing: %v", err)
	}
	defer adapterKey.Close()

	// Set the registry value as a string
	var valueStr string
	switch v := registryValue.(type) {
	case int:
		valueStr = fmt.Sprintf("%d", v)
	case string:
		valueStr = v
	default:
		valueStr = fmt.Sprintf("%v", v)
	}

	if err := adapterKey.SetStringValue(registryKeyword, valueStr); err != nil {
		return fmt.Errorf("failed to set registry value '%s': %v", registryKeyword, err)
	}

	return nil
}

// GetPNPDeviceDriverProperty retrieves the driver property for a PNP device by its InstanceId.
// Equivalent to PowerShell: Get-PnpDeviceProperty -InstanceId 'deviceid' | Where-Object KeyName -EQ "DEVPKEY_Device_Driver"
func GetPNPDeviceDriverProperty(instanceId string) (string, error) {
	registryPath := fmt.Sprintf(`SYSTEM\CurrentControlSet\Enum\%s`, instanceId)

	// Open the registry key
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, registryPath, registry.QUERY_VALUE)
	if err != nil {
		return "", fmt.Errorf("failed to open registry key for device '%s': %v", instanceId, err)
	}
	defer key.Close()

	// Read the Driver value
	driverValue, _, err := key.GetStringValue("Driver")
	if err != nil {
		return "", fmt.Errorf("failed to read Driver property for device '%s': %v", instanceId, err)
	}

	return driverValue, nil
}

// wmiConnection holds the WMI service connection.
type wmiConnection struct {
	unknown *ole.IUnknown
	wmi     *ole.IDispatch
	service *ole.IDispatch
}

// initWMI initializes a COM and WMI connection to the specified namespace.
// The caller is responsible for calling release() on the returned connection.
func initWMI(namespace string) (*wmiConnection, error) {
	// Initialize COM
	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		return nil, fmt.Errorf("failed to initialize COM: %v", err)
	}

	conn := &wmiConnection{}

	// Connect to WMI
	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		ole.CoUninitialize()
		return nil, fmt.Errorf("failed to create WMI object: %v", err)
	}
	conn.unknown = unknown

	wmi, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("failed to query interface: %v", err)
	}
	conn.wmi = wmi

	// Connect to WMI service
	serviceRaw, err := oleutil.CallMethod(wmi, "ConnectServer", nil, namespace)
	if err != nil {
		wmi.Release()
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("failed to connect to WMI namespace '%s': %v", namespace, err)
	}
	conn.service = serviceRaw.ToIDispatch()

	return conn, nil
}

// release releases all WMI resources and uninitializes COM.
func (c *wmiConnection) release() {
	if c.service != nil {
		c.service.Release()
	}
	if c.wmi != nil {
		c.wmi.Release()
	}
	if c.unknown != nil {
		c.unknown.Release()
	}
	ole.CoUninitialize()
}

// getAdapterDeviceID retrieves the DeviceID (NetCfgInstanceId) for a network adapter by name.
func getAdapterDeviceID(adapterName string) (string, error) {
	adapters, err := GetNetAdapter()
	if err != nil {
		return "", fmt.Errorf("failed to get network adapters: %v", err)
	}

	for _, adapter := range adapters {
		if adapter.Name == adapterName {
			return adapter.DeviceID, nil
		}
	}

	return "", fmt.Errorf("adapter '%s' not found", adapterName)
}

// parseRegistryPath parses a registry path and returns the root key and subpath.
// Handles paths like: "HKLM\SOFTWARE\..." or "SYSTEM\CurrentControlSet\..."
func parseRegistryPath(path string) (registry.Key, string, error) {
	// Check for common prefixes
	if len(path) >= 4 {
		prefix := path[:4]
		switch prefix {
		case "HKLM", "HKEY":
			// Find the backslash after the root
			for i := 4; i < len(path); i++ {
				if path[i] == '\\' {
					return registry.LOCAL_MACHINE, path[i+1:], nil
				}
			}
		case "HKCU":
			for i := 4; i < len(path); i++ {
				if path[i] == '\\' {
					return registry.CURRENT_USER, path[i+1:], nil
				}
			}
		case "HKCR":
			for i := 4; i < len(path); i++ {
				if path[i] == '\\' {
					return registry.CLASSES_ROOT, path[i+1:], nil
				}
			}
		}
	}

	// No prefix found, assume HKEY_LOCAL_MACHINE
	return registry.LOCAL_MACHINE, path, nil
}

// matchWildcard implements simple wildcard matching (* and ?).
// Similar to PowerShell's -like operator.
func matchWildcard(text, pattern string) bool {
	return matchPattern(toLower(text), toLower(pattern))
}

// toLower converts a string to lowercase without using strings package.
func toLower(s string) string {
	result := make([]rune, len(s))
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			result[i] = r + 32
		} else {
			result[i] = r
		}
	}
	return string(result)
}

// matchPattern performs the actual pattern matching algorithm.
func matchPattern(text, pattern string) bool {
	pLen := len(pattern)
	tLen := len(text)
	pIdx := 0
	tIdx := 0
	starIdx := -1
	matchIdx := 0

	for tIdx < tLen {
		if pIdx < pLen && (pattern[pIdx] == '?' || pattern[pIdx] == text[tIdx]) {
			pIdx++
			tIdx++
		} else if pIdx < pLen && pattern[pIdx] == '*' {
			starIdx = pIdx
			matchIdx = tIdx
			pIdx++
		} else if starIdx != -1 {
			pIdx = starIdx + 1
			matchIdx++
			tIdx = matchIdx
		} else {
			return false
		}
	}

	for pIdx < pLen && pattern[pIdx] == '*' {
		pIdx++
	}

	return pIdx == pLen
}
