package k8s

import (
	"flare-admin/http/model/k8sresource"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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
