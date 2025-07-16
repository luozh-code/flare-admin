package k8s

import (
	"flare-admin/http/model/k8sresource"
	"flare-admin/utils/common"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"time"
)

func TransferPodModelToPod(pod *k8sresource.PodInfo) *corev1.Pod {
	p := &corev1.Pod{
		ObjectMeta: v1.ObjectMeta{
			Name:        pod.MetaData.Name,
			Namespace:   pod.MetaData.Namespace,
			Labels:      pod.MetaData.Labels,
			Annotations: pod.MetaData.Annotations,
		},
		Spec: corev1.PodSpec{
			Containers: make([]corev1.Container, 0),
		},
	}
	for _, container := range pod.Spec.Containers {
		p.Spec.Containers = append(p.Spec.Containers, corev1.Container{
			Name:  container.Name,
			Image: container.Image,
			Args:  container.Args,
			Ports: TransferPortModelToContainerPort(container.Ports),
			Env:   TransferEnvModelToEnvVar(container.Env),
			Resources: corev1.ResourceRequirements{
				Requests: TransferResourceRequirementsToResourceList(container.Resources.Requests),
				Limits:   TransferResourceRequirementsToResourceList(container.Resources.Limits),
			},
		})
	}
	return p
}

func TransferPortModelToContainerPort(ports []k8sresource.ContainerPort) []corev1.ContainerPort {
	res := make([]corev1.ContainerPort, 0, len(ports))
	for _, port := range ports {
		res = append(res, corev1.ContainerPort{
			Name:          port.Name,
			ContainerPort: int32(port.ContainerPort),
			Protocol:      corev1.Protocol(port.Protocol),
		})
	}
	return res
}

func TransferEnvModelToEnvVar(envs []k8sresource.EnvVar) []corev1.EnvVar {
	res := make([]corev1.EnvVar, 0, len(envs))
	for _, env := range envs {
		res = append(res, corev1.EnvVar{
			Name:  env.Name,
			Value: env.Value,
		})
	}
	return res
}

func TransferResourceRequirementsToResourceList(reqs map[string]string) corev1.ResourceList {
	res := make(corev1.ResourceList)
	for k, v := range reqs {
		if v != "" {
			res[corev1.ResourceName(k)] = resource.MustParse(v) // 传值不正确会导致panic,前端一定要保证好！
		}
	}
	return res
}

func TransferPodToPodModel(pod *corev1.Pod) *k8sresource.PodInfo {
	p := &k8sresource.PodInfo{
		MetaData: k8sresource.Metadata{
			Name:              pod.ObjectMeta.Name,
			Namespace:         pod.ObjectMeta.Namespace,
			UID:               string(pod.ObjectMeta.UID),
			Labels:            pod.ObjectMeta.Labels,
			CreationTimestamp: pod.ObjectMeta.CreationTimestamp.Format(time.RFC3339),
			Annotations:       pod.ObjectMeta.Annotations,
		},
		Spec: k8sresource.PodSpec{
			NodeName:   pod.Spec.NodeName,
			Containers: make([]k8sresource.Container, 0),
		},
		Status: k8sresource.PodStatus{
			Phase:             string(pod.Status.Phase),
			PodIP:             pod.Status.PodIP,
			ContainerStatuses: make([]k8sresource.ContainerStatus, 0),
			DurationTime:      common.FormatDurationSinceNow(pod.Status.StartTime.Time),
		},
	}
	for _, container := range pod.Spec.Containers {
		p.Spec.Containers = append(p.Spec.Containers, k8sresource.Container{
			Name:  container.Name,
			Image: container.Image,
			Args:  container.Args,
			Ports: TransferContainerPortToPortModel(container.Ports),
			Env:   TransferEnvVarToEnvModel(container.Env),
			Resources: k8sresource.Resources{
				Requests: TransferResourceListToResourceRequirements(container.Resources.Requests),
				Limits:   TransferResourceListToResourceRequirements(container.Resources.Limits),
			},
		})
	}

	for _, containerStatus := range pod.Status.ContainerStatuses {
		p.Status.ContainerStatuses = append(p.Status.ContainerStatuses, k8sresource.ContainerStatus{
			Ready: containerStatus.Ready,
		})
	}
	return p
}
func TransferContainerPortToPortModel(ports []corev1.ContainerPort) []k8sresource.ContainerPort {
	res := make([]k8sresource.ContainerPort, 0, len(ports))
	for _, port := range ports {
		res = append(res, k8sresource.ContainerPort{
			Name:          port.Name,
			ContainerPort: int(port.ContainerPort),
			Protocol:      string(port.Protocol),
		})
	}
	return res
}
func TransferEnvVarToEnvModel(envs []corev1.EnvVar) []k8sresource.EnvVar {
	res := make([]k8sresource.EnvVar, 0, len(envs))
	for _, env := range envs {
		res = append(res, k8sresource.EnvVar{
			Name:  env.Name,
			Value: env.Value,
		})
	}
	return res
}
func TransferResourceListToResourceRequirements(reqs corev1.ResourceList) map[string]string {
	res := make(map[string]string)
	for k, v := range reqs {
		if v.String() != "" {
			res[string(k)] = v.String() // 传值不正确会导致panic,前端一定要保证好！
		}
	}
	return res
}
